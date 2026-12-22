package store_test

// Benchmarks of the paths the app uses all day, on synthetic data.
//
//	go test ./internal/store -run xxx -bench . -benchtime 20x
//
// By default they use a small generated database. For the heavy account
// (5,000 chats, 500,000 messages) point ATRIUM_BENCH_DB at a folder made by
// atrium-seed; it is copied, never changed.

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/IAMichan/atrium/core/internal/events"
	"github.com/IAMichan/atrium/core/internal/seed"
	"github.com/IAMichan/atrium/core/internal/store"
)

var (
	smallOnce sync.Once
	smallDir  string
)

func benchSource(b *testing.B) string {
	if dir := os.Getenv("ATRIUM_BENCH_DB"); dir != "" {
		return dir
	}
	smallOnce.Do(func() {
		dir, err := os.MkdirTemp("", "atrium-bench-")
		if err != nil {
			b.Fatal(err)
		}
		if _, err = seed.Generate(context.Background(), dir, seed.Small, 1); err != nil {
			b.Fatal(err)
		}
		smallDir = dir
	})
	return smallDir
}

func copyFile(b *testing.B, from, to string) {
	in, err := os.Open(from)
	if err != nil {
		b.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		b.Fatal(err)
	}
	defer out.Close()
	if _, err = io.Copy(out, in); err != nil {
		b.Fatal(err)
	}
}

type benchEnv struct {
	st  *store.Store
	hub *events.Hub
	db  *sql.DB // read-only view for picking ids
	// A chat with very many messages, one with a typical number, and a DM with an identity.
	busy, typical string
}

func newEnv(b *testing.B) *benchEnv {
	b.Helper()
	dir := b.TempDir()
	src := benchSource(b)
	copyFile(b, filepath.Join(src, "atrium.db"), filepath.Join(dir, "atrium.db"))
	hub := events.NewHub()
	st, err := store.Open(context.Background(), filepath.Join(dir, "atrium.db"), hub)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = st.Close() })
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "atrium.db")+"?mode=ro")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = db.Close() })
	e := &benchEnv{st: st, hub: hub, db: db}
	rows, err := db.Query(`SELECT chat_id FROM messages GROUP BY chat_id ORDER BY COUNT(*) DESC`)
	if err != nil {
		b.Fatal(err)
	}
	var ids []string
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		ids = append(ids, id)
	}
	_ = rows.Close()
	e.busy, e.typical = ids[0], ids[len(ids)/4]
	return e
}

func BenchmarkOpenColdStart(b *testing.B) {
	src := benchSource(b)
	dir := b.TempDir()
	copyFile(b, filepath.Join(src, "atrium.db"), filepath.Join(dir, "atrium.db"))
	for b.Loop() {
		st, err := store.Open(context.Background(), filepath.Join(dir, "atrium.db"), nil)
		if err != nil {
			b.Fatal(err)
		}
		if _, _, err = st.ListChats(context.Background(), store.ChatFilter{Limit: 200}); err != nil {
			b.Fatal(err)
		}
		_ = st.Close()
	}
}

func BenchmarkListChatsInbox(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, _, err := e.st.ListChats(context.Background(), store.ChatFilter{Filter: "inbox", Limit: 200}); err != nil {
			b.Fatal(err)
		}
	}
}

// The app loads the inbox in pages of 200 until there is no next cursor.
func BenchmarkListChatsAllPages(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		cursor := ""
		for {
			_, next, err := e.st.ListChats(context.Background(), store.ChatFilter{Filter: "inbox", Limit: 200, Cursor: cursor})
			if err != nil {
				b.Fatal(err)
			}
			if next == "" {
				break
			}
			cursor = next
		}
	}
}

func BenchmarkListChatsUnread(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, _, err := e.st.ListChats(context.Background(), store.ChatFilter{Filter: "unread", Limit: 200}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkListChatsArchived(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, _, err := e.st.ListChats(context.Background(), store.ChatFilter{Filter: "archived", Limit: 200}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetChat(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, err := e.st.GetChat(context.Background(), e.busy); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOpenChatBusy(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, _, err := e.st.ListMessages(context.Background(), []string{e.busy}, 0, 50); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOpenChatTypical(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, _, err := e.st.ListMessages(context.Background(), []string{e.typical}, 0, 50); err != nil {
			b.Fatal(err)
		}
	}
}

// Paging back through the busiest chat, 50 at a time, from the middle.
func BenchmarkPageOlderBusy(b *testing.B) {
	e := newEnv(b)
	var before int64
	if err := e.db.QueryRow(`SELECT ts FROM messages WHERE chat_id = ? ORDER BY ts LIMIT 1 OFFSET (SELECT COUNT(*)/2 FROM messages WHERE chat_id = ?)`, e.busy, e.busy).Scan(&before); err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, _, err := e.st.ListMessages(context.Background(), []string{e.busy}, before, 50); err != nil {
			b.Fatal(err)
		}
	}
}

func benchSearch(b *testing.B, input string) {
	e := newEnv(b)
	q := store.ParseSearch(input)
	q.Limit = 30
	for b.Loop() {
		if _, err := e.st.SearchMessages(context.Background(), q); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearchCommonWord(b *testing.B)   { benchSearch(b, "meeting") }
func BenchmarkSearchRareWord(b *testing.B)     { benchSearch(b, "bakorisa") }
func BenchmarkSearchTwoWords(b *testing.B)     { benchSearch(b, "the plan") }
func BenchmarkSearchShortPrefix(b *testing.B)  { benchSearch(b, "co") }
func BenchmarkSearchOneLetter(b *testing.B)    { benchSearch(b, "a") }
func BenchmarkSearchFromFilter(b *testing.B)   { benchSearch(b, "meeting from:sanne") }
func BenchmarkSearchFromMe(b *testing.B)       { benchSearch(b, "plan from:me") }
func BenchmarkSearchInNetwork(b *testing.B)    { benchSearch(b, "meeting in:whatsapp") }
func BenchmarkSearchHasPhoto(b *testing.B)     { benchSearch(b, "has:photo") }
func BenchmarkSearchHasLinkWord(b *testing.B)  { benchSearch(b, "plan has:link") }
func BenchmarkSearchDates(b *testing.B)        { benchSearch(b, "meeting after:2026-01-01 before:2026-06-01") }
func BenchmarkSearchFilterOnly(b *testing.B)   { benchSearch(b, "from:sanne") }
func BenchmarkSearchNoHit(b *testing.B)        { benchSearch(b, "zzzzqqq") }
func BenchmarkSearchInChatTitle(b *testing.B)  { benchSearch(b, "meeting in:family") }
func BenchmarkSearchDatesOnly(b *testing.B)    { benchSearch(b, "after:2026-12-01") }
func BenchmarkSearchWordAndPhoto(b *testing.B) { benchSearch(b, "meeting has:photo") }

func BenchmarkSearchChats(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, err := e.st.SearchChats(context.Background(), "san", 30); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkListContacts(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, err := e.st.ListContacts(context.Background(), "", 500); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkListContactsSearch(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, err := e.st.ListContacts(context.Background(), "san", 30); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSuggestions(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, err := e.st.Suggestions(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBookmarks(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, err := e.st.Bookmarks(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}

// One incoming live message: insert, bump the chat, three events.
func BenchmarkInsertIncoming(b *testing.B) {
	e := newEnv(b)
	ctx := context.Background()
	i := 0
	for b.Loop() {
		i++
		_, err := e.st.InsertMessage(ctx, store.NewMessage{
			ID: fmt.Sprintf("bench-%d", i), ChatID: e.busy, SenderID: "x", SenderName: "X", Text: "A new message", CountUnread: true,
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

// A burst of 1,000 incoming messages over 50 chats, with a client listening.
func BenchmarkBurst1000(b *testing.B) {
	e := newEnv(b)
	ctx := context.Background()
	rows, err := e.db.Query(`SELECT id FROM chats LIMIT 50`)
	if err != nil {
		b.Fatal(err)
	}
	var chats []string
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		chats = append(chats, id)
	}
	_ = rows.Close()
	_, _, ch, cancel := e.hub.Subscribe(0)
	defer cancel()
	go func() {
		for range ch {
		}
	}()
	n := 0
	for b.Loop() {
		for range 1000 {
			n++
			if _, err = e.st.InsertMessage(ctx, store.NewMessage{
				ID: fmt.Sprintf("burst-%d", n), ChatID: chats[n%len(chats)], SenderID: "x", SenderName: "X", Text: "Burst message", CountUnread: true,
			}); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// Backfill: a network delivers 50,000 old messages, one InsertMessage each.
func BenchmarkBackfill50k(b *testing.B) {
	e := newEnv(b)
	ctx := context.Background()
	n := 0
	for b.Loop() {
		for range 50_000 {
			n++
			if _, err := e.st.InsertMessage(ctx, store.NewMessage{
				ID: fmt.Sprintf("back-%d", n), ChatID: e.typical, SenderID: "x", SenderName: "X", Text: "Old message from the past",
				Timestamp: int64(1_500_000_000_000 + n),
			}); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// Reading while a backfill is writing: the UI must not wait behind it.
func BenchmarkOpenChatDuringBackfill(b *testing.B) {
	e := newEnv(b)
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for n := 0; ctx.Err() == nil; n++ {
			_, _ = e.st.InsertMessage(ctx, store.NewMessage{
				ID: fmt.Sprintf("bf-%d", n), ChatID: e.typical, SenderID: "x", Text: "Old", Timestamp: int64(1_400_000_000_000 + n),
			})
		}
	}()
	for b.Loop() {
		if _, _, err := e.st.ListMessages(context.Background(), []string{e.busy}, 0, 50); err != nil {
			b.Fatal(err)
		}
	}
	stop()
	<-done
}

func BenchmarkMarkRead(b *testing.B) {
	e := newEnv(b)
	for b.Loop() {
		if _, err := e.st.MarkChatRead(context.Background(), e.busy); err != nil {
			b.Fatal(err)
		}
	}
}

// The same backfill, in batches of 500 as the bridges now write it.
func BenchmarkBackfill50kBatched(b *testing.B) {
	e := newEnv(b)
	ctx := context.Background()
	n := 0
	for b.Loop() {
		for range 100 {
			batch := make([]store.NewMessage, 0, 500)
			for range 500 {
				n++
				batch = append(batch, store.NewMessage{
					ID: fmt.Sprintf("bb-%d", n), ChatID: e.typical, SenderID: "x", SenderName: "X", Text: "Old message from the past",
					Timestamp: int64(1_500_000_000_000 + n),
				})
			}
			if _, err := e.st.InsertMessages(ctx, batch); err != nil {
				b.Fatal(err)
			}
		}
	}
}
