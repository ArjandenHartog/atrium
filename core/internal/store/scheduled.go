package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/IAMichan/atrium/core/internal/model"
)

const scheduledSelect = `SELECT id, chat_id, text, reply_to_id, send_at, cancel_on_reply, created_at, error, thread_root, mentions FROM scheduled`

func scanScheduled(sc interface{ Scan(...any) error }) (*model.Scheduled, error) {
	var m model.Scheduled
	var cancel int
	var mentions string
	err := sc.Scan(&m.ID, &m.ChatID, &m.Text, &m.ReplyTo, &m.SendAt, &cancel, &m.CreatedAt, &m.Error, &m.ThreadRoot, &mentions)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	m.CancelOnReply = cancel == 1
	if mentions != "" {
		_ = json.Unmarshal([]byte(mentions), &m.Mentions)
	}
	return &m, err
}

func (s *Store) queryScheduled(ctx context.Context, where string, args ...any) ([]*model.Scheduled, error) {
	rows, err := s.w.QueryContext(ctx, scheduledSelect+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Scheduled{}
	for rows.Next() {
		m, err := scanScheduled(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// AddScheduled stores a message that will be sent at m.SendAt.
func (s *Store) AddScheduled(ctx context.Context, m model.Scheduled) (*model.Scheduled, error) {
	m.CreatedAt = now()
	mentions := ""
	if len(m.Mentions) > 0 {
		raw, _ := json.Marshal(m.Mentions)
		mentions = string(raw)
	}
	_, err := s.w.ExecContext(ctx, `
		INSERT INTO scheduled (id, chat_id, text, reply_to_id, send_at, cancel_on_reply, created_at, thread_root, mentions)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (id) DO NOTHING`,
		m.ID, m.ChatID, m.Text, m.ReplyTo, m.SendAt, b2i(m.CancelOnReply), m.CreatedAt, m.ThreadRoot, mentions)
	if err != nil {
		return nil, err
	}
	return s.emitScheduled(ctx, m.ID)
}

func (s *Store) emitScheduled(ctx context.Context, id string) (*model.Scheduled, error) {
	m, err := s.GetScheduled(ctx, id)
	if err == nil {
		s.emit("scheduled.updated", m)
	}
	return m, err
}

func (s *Store) GetScheduled(ctx context.Context, id string) (*model.Scheduled, error) {
	return scanScheduled(s.w.QueryRowContext(ctx, scheduledSelect+` WHERE id = ?`, id))
}

// ListScheduled returns everything that still has to be sent, soonest first.
func (s *Store) ListScheduled(ctx context.Context) ([]*model.Scheduled, error) {
	return s.queryScheduled(ctx, ` ORDER BY send_at, created_at`)
}

// DueScheduled returns messages whose time has come. Failed ones wait for
// the user and are left out.
func (s *Store) DueScheduled(ctx context.Context) ([]*model.Scheduled, error) {
	return s.queryScheduled(ctx, ` WHERE error = '' AND send_at <= ? ORDER BY send_at, created_at`, now())
}

// Values of the error field that are states, not reasons: a message that is being
// handed to the network right now, and one that was, when the program ended.
const (
	ScheduledSending     = "sending"
	ScheduledInterrupted = "interrupted"
)

// BeginSending marks a message as being sent, before anything leaves the computer. Only
// one caller gets it: a second one (or a second tick) finds it taken. If the program ends
// now, the message is not lost and not sent again: it comes back as interrupted.
func (s *Store) BeginSending(ctx context.Context, id string) error {
	res, err := s.w.ExecContext(ctx, `UPDATE scheduled SET error = ? WHERE id = ? AND error <> ?`, ScheduledSending, id, ScheduledSending)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if _, gerr := s.GetScheduled(ctx, id); gerr != nil {
			return gerr
		}
		return ErrBusy
	}
	return nil
}

// ErrBusy is returned for something that is already being done.
var ErrBusy = errors.New("store: already in progress")

// ScheduledPatch changes a scheduled message; nil fields stay as they are.
type ScheduledPatch struct {
	Text   *string
	SendAt *int64
}

// PatchScheduled changes text and/or time and clears an earlier error. While the message is
// being sent it refuses with ErrBusy, in the same statement: clearing the "sending" mark would
// let the next tick send the same message a second time.
func (s *Store) PatchScheduled(ctx context.Context, id string, p ScheduledPatch) (*model.Scheduled, error) {
	sets, args := []string{"error = ''"}, []any{}
	if p.Text != nil {
		sets, args = append(sets, "text = ?"), append(args, *p.Text)
	}
	if p.SendAt != nil {
		sets, args = append(sets, "send_at = ?"), append(args, *p.SendAt)
	}
	res, err := s.w.ExecContext(ctx, `UPDATE scheduled SET `+strings.Join(sets, ", ")+` WHERE id = ? AND error <> ?`, append(args, id, ScheduledSending)...)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var one int
		if err := s.w.QueryRowContext(ctx, `SELECT 1 FROM scheduled WHERE id = ?`, id).Scan(&one); err == nil {
			return nil, ErrBusy
		}
		return nil, ErrNotFound
	}
	return s.emitScheduled(ctx, id)
}

// FailScheduled keeps a message that could not be sent, with the reason.
func (s *Store) FailScheduled(ctx context.Context, id, reason string) error {
	if _, err := s.w.ExecContext(ctx, `UPDATE scheduled SET error = ? WHERE id = ?`, reason, id); err != nil {
		return err
	}
	_, err := s.emitScheduled(ctx, id)
	return err
}

// RemoveScheduled deletes a scheduled message. It returns ErrNotFound when it
// is already gone, so an undo that comes too late can be told apart.
func (s *Store) RemoveScheduled(ctx context.Context, id string) error {
	res, err := s.w.ExecContext(ctx, `DELETE FROM scheduled WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	s.emit("scheduled.removed", map[string]string{"id": id})
	return nil
}

// cancelOnReply drops messages that were only wanted without an answer.
func (s *Store) cancelOnReply(ctx context.Context, chatID string) error {
	list, err := s.queryScheduled(ctx, ` WHERE chat_id = ? AND cancel_on_reply = 1`, chatID)
	if err != nil {
		return err
	}
	for _, m := range list {
		if err = s.RemoveScheduled(ctx, m.ID); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return nil
}
