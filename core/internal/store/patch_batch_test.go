package store

import (
	"context"
	"fmt"
	"github.com/IAMichan/atrium/core/internal/model"
	"testing"
	"time"
)

func TestPatchChatsOneTransactionOneEvent(t *testing.T) {
	s, ctx := open(t), context.Background()
	var ids []string
	for i := range 700 {
		ids = append(ids, dm(t, s, "whatsapp", fmt.Sprintf("p%d", i), fmt.Sprintf("P%d", i)).ID)
	}
	_, _, ch, cancel := s.hub.Subscribe(s.hub.Seq())
	defer cancel()
	archived := true
	batch := append(append([]string(nil), ids...), "does-not-exist")
	start := time.Now()
	results, err := s.PatchChats(ctx, batch, ChatPatch{Archived: &archived})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("700 chats patched in %v", time.Since(start))
	ok, missing := 0, 0
	for _, r := range results {
		switch {
		case r.OK:
			ok++
		case r.Error == "not_found":
			missing++
		}
	}
	if ok != 700 || missing != 1 || len(results) != 701 {
		t.Fatalf("ok %d, missing %d, results %d", ok, missing, len(results))
	}
	for _, id := range []string{ids[0], ids[699]} {
		if !must[*model.Chat](t)(s.GetChat(ctx, id)).Archived {
			t.Fatalf("%s is not archived", id)
		}
	}
	// 700 chats make two events (500 each at most), not 700.
	events := 0
	for deadline := time.After(300 * time.Millisecond); ; {
		select {
		case e := <-ch:
			if e.Type == "chat.updated" {
				t.Fatal("a batch must not send one event per chat")
			}
			if e.Type == "chats.updated" {
				events++
			}
			continue
		case <-deadline:
		}
		break
	}
	if events != 2 {
		t.Fatalf("%d chats.updated events, want 2", events)
	}
	// Undo: the same call the other way round.
	archived = false
	if _, err = s.PatchChats(ctx, ids, ChatPatch{Archived: &archived}); err != nil {
		t.Fatal(err)
	}
	if must[*model.Chat](t)(s.GetChat(ctx, ids[5])).Archived {
		t.Fatal("undo did not restore the chat")
	}
	if _, err = s.PatchChats(ctx, make([]string, patchBatchMax+1), ChatPatch{}); err == nil {
		t.Fatal("more than the limit must be refused")
	}
}
