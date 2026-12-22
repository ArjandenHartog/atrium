package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IAMichan/atrium/core/internal/events"
)

// schemaOf lists every table, index and trigger with its SQL, plus the columns of each table.
func schemaOf(t *testing.T, path string) map[string]string {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	out := map[string]string{}
	rows, err := db.Query(`SELECT type, name, COALESCE(sql, '') FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var typ, name, def string
		if err = rows.Scan(&typ, &name, &def); err != nil {
			t.Fatal(err)
		}
		out[typ+" "+name] = def
		if typ == "table" {
			tables = append(tables, name)
		}
	}
	_ = rows.Close()
	for _, name := range tables {
		cols, err := db.Query(fmt.Sprintf(`SELECT name, type, "notnull", COALESCE(dflt_value, '') FROM pragma_table_info('%s')`, name))
		if err != nil {
			continue // virtual tables
		}
		for cols.Next() {
			var c, ty, nn, d string
			_ = cols.Scan(&c, &ty, &nn, &d)
			out["column "+name+"."+c] = ty + " " + nn + " " + d
		}
		_ = cols.Close()
	}
	return out
}

// An upgrade from any earlier version must end with exactly the schema a new database gets, and
// opening again changes nothing. Later migrations (indexes, sync-related columns) are appended in
// order, never inserted, so a database from before any of them is upgraded step by step.
func TestMigrationsFromEveryVersion(t *testing.T) {
	ctx := context.Background()
	fresh := filepath.Join(t.TempDir(), "fresh.db")
	s, err := Open(ctx, fresh, events.NewHub())
	if err != nil {
		t.Fatal(err)
	}
	s.bg.Wait()
	_ = s.Close()
	want := schemaOf(t, fresh)

	var version int
	check := func(path string) {
		db, _ := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
		defer db.Close()
		if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != len(migrations) {
			t.Fatalf("user_version %d, want %d (%v)", version, len(migrations), err)
		}
	}
	check(fresh)

	for k := 0; k < len(migrations); k++ {
		path := filepath.Join(t.TempDir(), fmt.Sprintf("v%d.db", k))
		old, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_pragma=journal_mode(WAL)")
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < k; i++ { // a database as an older release left it
			if _, err = old.Exec(migrations[i]); err != nil {
				t.Fatalf("setup %d: %v", i+1, err)
			}
		}
		if _, err = old.Exec(fmt.Sprintf("PRAGMA user_version = %d", k)); err != nil {
			t.Fatal(err)
		}
		_ = old.Close()
		for round := 1; round <= 2; round++ { // the second open must be a no-op
			st, err := Open(ctx, path, events.NewHub())
			if err != nil {
				t.Fatalf("from version %d, open %d: %v", k, round, err)
			}
			st.bg.Wait() // the background indexes finish (Close waits for them as well)
			_ = st.Close()
			check(path)
			if got := schemaOf(t, path); !reflect.DeepEqual(got, want) {
				for key, v := range want {
					if got[key] != v {
						t.Errorf("from version %d: %s differs:\n got %q\nwant %q", k, key, got[key], v)
					}
				}
				t.FailNow()
			}
		}
	}
}

// Rows written by an old release survive every later migration, and a database from a newer
// release is refused with a clear message instead of being opened and damaged.
func TestMigrationKeepsRowsAndRefusesANewerDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec(migrations[0]); err != nil { // the first release
		t.Fatal(err)
	}
	for _, q := range []string{
		`PRAGMA user_version = 1`,
		`INSERT INTO accounts (id, network, display_name, created_at) VALUES ('a1', 'signal', 'Old name', 1)`,
		`INSERT INTO chats (id, room_id, account_id, title) VALUES ('c1', '!r:x', 'a1', 'Old chat')`,
		`INSERT INTO messages (id, chat_id, ts, text) VALUES ('m1', 'c1', 5, 'hello from before')`,
		`INSERT INTO messages (id, chat_id, ts, kind, text) VALUES ('m2', 'c1', 6, 'notice', 'You received a view once message. For added privacy, you can only open it on the WhatsApp app.')`,
		`INSERT INTO messages (id, chat_id, ts, text) VALUES ('m3', 'c1', 7, 'You received a view once message, I think')`,
	} {
		if _, err = old.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	_ = old.Close()
	st, err := Open(ctx, path, events.NewHub())
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	st.bg.Wait()
	var title, text, custom string
	var readOnly int
	if err = st.r.QueryRowContext(ctx, `SELECT c.title, c.read_only, m.text, a.custom_name FROM chats c JOIN messages m ON m.chat_id = c.id JOIN accounts a ON a.id = c.account_id WHERE m.id = 'm1'`).
		Scan(&title, &readOnly, &text, &custom); err != nil {
		t.Fatalf("rows after the upgrade: %v", err)
	}
	if title != "Old chat" || text != "hello from before" || readOnly != 0 || custom != "" {
		t.Errorf("rows changed by the upgrade: %q %q %d %q", title, text, readOnly, custom)
	}
	// The long view-once notice became a kind of its own; the same words from a person did not.
	for id, want := range map[string]string{"m2": "view_once View-once message", "m3": "text You received a view once message, I think"} {
		var got string
		if err = st.r.QueryRowContext(ctx, `SELECT kind || ' ' || text FROM messages WHERE id = ?`, id).Scan(&got); err != nil || got != want {
			t.Errorf("%s: got %q, want %q (%v)", id, got, want, err)
		}
	}
	_ = st.Close()

	// A newer database is not touched.
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(fmt.Sprintf("PRAGMA user_version = %d", len(migrations)+3)); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	if st, err = Open(ctx, path, events.NewHub()); err == nil {
		_ = st.Close()
		t.Fatal("a database from a newer version was opened")
	} else if !strings.Contains(err.Error(), "newer version") {
		t.Errorf("unclear message: %v", err)
	}
}
