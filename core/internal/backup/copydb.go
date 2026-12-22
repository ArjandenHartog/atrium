package backup

import (
	"context"
	"database/sql"
	"errors"

	"modernc.org/sqlite"
)

// CopyDB makes a consistent copy of a SQLite database that is in use, page by page. (VACUUM INTO
// is not an option: it may renumber rows, and the search index points at row numbers.)
func CopyDB(ctx context.Context, db *sql.DB, to string) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	return conn.Raw(func(driverConn any) error {
		from, ok := driverConn.(interface {
			NewBackup(dstURI string) (*sqlite.Backup, error)
		})
		if !ok {
			return errors.New("this database cannot be copied")
		}
		b, err := from.NewBackup(to)
		if err != nil {
			return err
		}
		_, err = b.Step(-1)
		return errors.Join(err, b.Finish())
	})
}
