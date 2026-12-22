package schedule

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/IAMichan/atrium/core/internal/events"
	"github.com/IAMichan/atrium/core/internal/model"
	"github.com/IAMichan/atrium/core/internal/store"
)

type fakeSender struct {
	sent chan string
	err  error
}

func (f *fakeSender) SendText(_ context.Context, _ *model.Chat, out model.Outgoing) (*model.Message, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.sent <- out.Text
	return &model.Message{Text: out.Text}, nil
}

func setup(t *testing.T, sender *fakeSender) (*store.Store, *Scheduler, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "test.db"), events.NewHub())
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.ResolveChat(ctx, "!r:x", store.ChatMeta{AccountID: "a", Network: "signal", Kind: "group", Title: "Team"})
	if err != nil {
		t.Fatal(err)
	}
	s := New(zerolog.Nop(), st, sender)
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done; _ = st.Close() })
	return st, s, c.ID
}

func TestSendsOnTime(t *testing.T) {
	sender := &fakeSender{sent: make(chan string, 4)}
	st, s, chat := setup(t, sender)
	ctx := context.Background()
	at := time.Now().Add(400 * time.Millisecond)
	for _, id := range []string{"keep", "undo"} {
		if _, err := st.AddScheduled(ctx, model.Scheduled{ID: id, ChatID: chat, Text: id, SendAt: at.UnixMilli()}); err != nil {
			t.Fatal(err)
		}
	}
	s.Wake()
	if err := st.RemoveScheduled(ctx, "undo"); err != nil {
		t.Fatal(err)
	}
	select {
	case text := <-sender.sent:
		if text != "keep" || time.Now().Before(at.Add(-time.Millisecond)) {
			t.Errorf("sent %q at %v, planned for %v", text, time.Now(), at)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing was sent")
	}
	select {
	case text := <-sender.sent:
		t.Errorf("%q was sent as well", text)
	case <-time.After(400 * time.Millisecond):
	}
}

func TestFailureIsKept(t *testing.T) {
	st, s, chat := setup(t, &fakeSender{err: errors.New("offline")})
	ctx := context.Background()
	if _, err := st.AddScheduled(ctx, model.Scheduled{ID: "x", ChatID: chat, Text: "hi", SendAt: time.Now().UnixMilli()}); err != nil {
		t.Fatal(err)
	}
	s.Wake()
	for range 100 {
		if m, err := st.GetScheduled(ctx, "x"); err == nil && m.Error == "offline" && m.Text == "hi" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the message was lost instead of marked as failed")
}

// blockingSender never finishes: the program "ends" while a message is being sent.
type blockingSender struct {
	started chan struct{}
	release chan struct{}
	sent    chan string
}

func (b *blockingSender) SendText(ctx context.Context, _ *model.Chat, out model.Outgoing) (*model.Message, error) {
	select {
	case b.started <- struct{}{}:
	default:
	}
	select {
	case <-b.release:
		b.sent <- out.Text
		return &model.Message{Text: out.Text}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestAMessageBeingSentWhenTheProgramEndsIsNeverLostOrSentTwice(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(ctx, path, events.NewHub())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	chat, err := st.ResolveChat(ctx, "!r:x", store.ChatMeta{AccountID: "a", Network: "signal", Kind: "group", Title: "Team"})
	if err != nil {
		t.Fatal(err)
	}
	bs := &blockingSender{started: make(chan struct{}, 1), release: make(chan struct{}), sent: make(chan string, 4)}
	if _, err = st.AddScheduled(ctx, model.Scheduled{ID: "m1", ChatID: chat.ID, Text: "important", SendAt: time.Now().UnixMilli()}); err != nil {
		t.Fatal(err)
	}
	runCtx, stop := context.WithCancel(ctx)
	s := New(zerolog.Nop(), st, bs)
	go s.Run(runCtx)
	select {
	case <-bs.started:
	case <-time.After(5 * time.Second):
		t.Fatal("sending never started")
	}
	// It is marked while it is out the door, and nobody else can start it.
	if m, _ := st.GetScheduled(ctx, "m1"); m == nil || m.Error != store.ScheduledSending {
		t.Fatalf("a message in flight: %+v", m)
	}
	short, cancelShort := context.WithTimeout(ctx, 5*time.Second) // without the mark this would wait for ever
	defer cancelShort()
	if _, err = s.SendNow(short, &model.Scheduled{ID: "m1", ChatID: chat.ID, Text: "important"}); !errors.Is(err, store.ErrBusy) {
		t.Errorf("a second send of the same message: %v", err)
	}
	// The program ends here: a new run opens the same database.
	stop()
	st2, err := store.Open(ctx, path, events.NewHub())
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	m, err := st2.GetScheduled(ctx, "m1")
	if err != nil {
		t.Fatalf("the message is gone after the restart: %v", err)
	}
	if m.Error != store.ScheduledInterrupted {
		t.Errorf("after the restart the message says %q, want %q", m.Error, store.ScheduledInterrupted)
	}
	if due, _ := st2.DueScheduled(ctx); len(due) != 0 {
		t.Error("an interrupted message would be sent again by itself")
	}
	// The person decides: send again.
	s2 := New(zerolog.Nop(), st2, bs)
	close(bs.release)
	if _, err = s2.SendNow(ctx, m); err != nil {
		t.Fatalf("send again: %v", err)
	}
	if _, err = st2.GetScheduled(ctx, "m1"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a message that was sent is still on the list: %v", err)
	}
}
