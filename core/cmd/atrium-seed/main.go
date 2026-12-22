// Command atrium-seed fills a data directory with synthetic data (many
// chats, messages and contacts) to measure Atrium with a heavy account.
//
//	atrium-seed -dir ./data -size heavy
//
// Start the core on it with: atriumd --data-dir ./data
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/IAMichan/atrium/core/internal/seed"
)

func main() {
	dir := flag.String("dir", "", "data directory to fill (must not hold a database yet)")
	size := flag.String("size", "heavy", "small, medium or heavy (5,000 chats, 500,000 messages, 10,000 contacts, 10 networks)")
	n := flag.Uint64("seed", 1, "random seed; the same seed gives the same data")
	flag.Parse()
	sz, ok := seed.Named(*size)
	if !ok || *dir == "" {
		flag.Usage()
		os.Exit(2)
	}
	if _, err := os.Stat(*dir + "/atrium.db"); err == nil {
		fmt.Fprintln(os.Stderr, "atrium-seed: there is already a database in", *dir)
		os.Exit(1)
	}
	stats, err := seed.Generate(context.Background(), *dir, sz, *n)
	if err != nil {
		fmt.Fprintln(os.Stderr, "atrium-seed:", err)
		os.Exit(1)
	}
	fmt.Printf("accounts %d, contacts %d, identities %d, chats %d, messages %d, media %d (%.0f MB db, %.0f MB media) in %s\n",
		stats.Accounts, stats.Contacts, stats.Identities, stats.Chats, stats.Messages, stats.Media,
		float64(stats.DBBytes)/1e6, float64(stats.MediaBytes)/1e6, stats.Took.Round(1e8))
}
