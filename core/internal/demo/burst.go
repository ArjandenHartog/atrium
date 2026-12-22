package demo

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/IAMichan/atrium/core/internal/seed"
	"github.com/IAMichan/atrium/core/internal/store"
)

// startBurst is a developer tool for measuring how the app copes with a flood
// of incoming messages (scripts/perf.mjs). It only exists in the demo core and
// only when ATRIUM_DEMO_BURST is set to "count:seconds:delay", for example
// "500:10:12": after the delay, count messages arrive over that many seconds,
// spread over the first chats. It adds nothing to the API.
func (s *Sim) startBurst() {
	spec := os.Getenv("ATRIUM_DEMO_BURST")
	if spec == "" {
		return
	}
	parts := strings.Split(spec, ":")
	num := func(i, def int) int {
		if i < len(parts) {
			if v, err := strconv.Atoi(parts[i]); err == nil && v > 0 {
				return v
			}
		}
		return def
	}
	count, seconds, delay := num(0, 500), num(1, 10), num(2, 12)
	go func() {
		select {
		case <-s.ctx.Done():
			return
		case <-time.After(time.Duration(delay) * time.Second):
		}
		chats, _, err := s.store.ListChats(s.ctx, store.ChatFilter{Filter: "inbox", Limit: 20})
		if err != nil || len(chats) == 0 {
			return
		}
		tick := time.NewTicker(time.Duration(seconds) * time.Second / time.Duration(count))
		defer tick.Stop()
		for i := 0; i < count; i++ {
			select {
			case <-s.ctx.Done():
				return
			case <-tick.C:
			}
			ch := chats[i%len(chats)]
			_, _ = s.store.InsertMessage(context.Background(), store.NewMessage{
				ID: s.nextID(), ChatID: ch.ID, SenderID: ch.OtherRemoteID, SenderName: ch.Title,
				Text: fmt.Sprintf("burst %d", i+1), CountUnread: true,
			})
		}
	}()
}

// Preload fills the demo data folder with a generated account when
// ATRIUM_DEMO_COPY names a seeded folder (copied) or ATRIUM_DEMO_SIZE names a size
// (small, medium or heavy), so the burst can be
// measured against thousands of chats. Developer tool; without the variable
// it does nothing.
func Preload(ctx context.Context, dir string) error {
	if from := os.Getenv("ATRIUM_DEMO_COPY"); from != "" {
		return os.CopyFS(dir, os.DirFS(from))
	}
	name := os.Getenv("ATRIUM_DEMO_SIZE")
	if name == "" {
		return nil
	}
	size, ok := seed.Named(name)
	if !ok {
		return fmt.Errorf("unknown ATRIUM_DEMO_SIZE %q", name)
	}
	_, err := seed.Generate(ctx, dir, size, 1)
	return err
}
