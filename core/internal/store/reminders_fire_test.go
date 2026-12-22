package store

import (
	"context"
	"github.com/IAMichan/atrium/core/internal/events"
	"testing"
	"time"

	"github.com/IAMichan/atrium/core/internal/model"
)

func waitFor(t *testing.T, ch <-chan events.Event, typ string) events.Event {
	t.Helper()
	for {
		select {
		case ev := <-ch:
			if ev.Type == typ {
				return ev
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("no %s event", typ)
		}
	}
}

func TestFiringAReminderIsAllOrNothingAndTheAnnouncementSurvivesACrash(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	c := dm(t, s, "signal", "bob", "Bob")
	if _, err := s.SaveReminder(ctx, model.Reminder{ID: "r1", ChatID: c.ID, Note: "call", At: time.Now().Add(-time.Minute).UnixMilli()}); err != nil {
		t.Fatal(err)
	}
	_, _, evs, cancel := s.hub.Subscribe(s.hub.Seq())
	defer cancel()

	// A crash right after the change is saved: the reminder is gone and the chat is back,
	// and the announcement is on disk, not yet sent.
	tx, _ := s.w.BeginTx(ctx, nil)
	_, _ = tx.ExecContext(ctx, `DELETE FROM reminders WHERE id = 'r1'`)
	_, _ = tx.ExecContext(ctx, `UPDATE chats SET unread_count = 1 WHERE id = ?`, c.ID)
	_, _ = tx.ExecContext(ctx, `INSERT INTO pending_events (type, data, created_at) VALUES ('reminder.fired', '{"id":"r1"}', 1)`)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// The next run (after a restart) sends it, once.
	if err := s.FireReminders(ctx); err != nil {
		t.Fatal(err)
	}
	waitFor(t, evs, "reminder.fired")
	var n int
	_ = s.w.QueryRowContext(ctx, `SELECT count(*) FROM pending_events`).Scan(&n)
	if n != 0 {
		t.Errorf("%d announcements left after they were sent", n)
	}
	if err := s.FireReminders(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-evs:
		if ev.Type == "reminder.fired" {
			t.Error("the announcement was sent twice")
		}
	case <-time.After(100 * time.Millisecond):
	}
}

func TestFiringARemindersBringsTheChatBackAndAnnouncesIt(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	c := dm(t, s, "signal", "bob", "Bob")
	if _, err := s.PatchChat(ctx, c.ID, ChatPatch{Archived: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	_, _, evs, cancel := s.hub.Subscribe(s.hub.Seq())
	defer cancel()
	if _, err := s.SaveReminder(ctx, model.Reminder{ID: "r1", ChatID: c.ID, Note: "call", At: time.Now().Add(-time.Minute).UnixMilli()}); err != nil {
		t.Fatal(err)
	}
	if err := s.FireReminders(ctx); err != nil {
		t.Fatal(err)
	}
	waitFor(t, evs, "reminder.fired")
	got, _ := s.GetChat(ctx, c.ID)
	if got.Archived || got.UnreadCount < 1 {
		t.Errorf("chat after the reminder: %+v", got)
	}
	if l, _ := s.ListReminders(ctx); len(l) != 0 {
		t.Errorf("reminders left: %d", len(l))
	}
}

func ptr[T any](v T) *T { return &v }
