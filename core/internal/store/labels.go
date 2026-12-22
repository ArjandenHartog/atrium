package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"github.com/IAMichan/atrium/core/internal/model"
)

const labelSelect = `SELECT id, name, color, icon, position, hide_from_inbox, hours, snoozed_until FROM labels`

func scanLabel(sc interface{ Scan(...any) error }) (*model.Label, error) {
	var l model.Label
	var hide int
	var hours string
	err := sc.Scan(&l.ID, &l.Name, &l.Color, &l.Icon, &l.Position, &hide, &hours, &l.SnoozedUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	l.HideFromInbox = hide == 1
	if hours != "" {
		_ = json.Unmarshal([]byte(hours), &l.Hours)
	}
	return &l, nil
}

func (s *Store) ListLabels(ctx context.Context) ([]*model.Label, error) {
	rows, err := s.r.QueryContext(ctx, labelSelect+` ORDER BY position, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Label{}
	for rows.Next() {
		l, err := scanLabel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Store) GetLabel(ctx context.Context, id string) (*model.Label, error) {
	return scanLabel(s.w.QueryRowContext(ctx, labelSelect+` WHERE id = ?`, id))
}

// SaveLabel creates or replaces a label.
func (s *Store) SaveLabel(ctx context.Context, l model.Label) (*model.Label, error) {
	hours := ""
	if l.Hours != nil {
		raw, _ := json.Marshal(l.Hours)
		hours = string(raw)
	}
	_, err := s.w.ExecContext(ctx, `
		INSERT INTO labels (id, name, color, icon, position, hide_from_inbox, hours, snoozed_until)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, color = excluded.color, icon = excluded.icon,
			position = excluded.position, hide_from_inbox = excluded.hide_from_inbox, hours = excluded.hours,
			snoozed_until = excluded.snoozed_until`,
		l.ID, l.Name, l.Color, l.Icon, l.Position, b2i(l.HideFromInbox), hours, l.SnoozedUntil)
	if err != nil {
		return nil, err
	}
	out, err := s.GetLabel(ctx, l.ID)
	if err == nil {
		s.emit("label.updated", out)
	}
	return out, err
}

// DeleteLabel removes a label from all chats; the chats stay.
func (s *Store) DeleteLabel(ctx context.Context, id string) error {
	rows, err := s.w.QueryContext(ctx, `SELECT chat_id FROM chat_labels WHERE label_id = ?`, id)
	if err != nil {
		return err
	}
	var chats []string
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil {
			chats = append(chats, c)
		}
	}
	if err = rows.Close(); err != nil {
		return err
	}
	res, err := s.w.ExecContext(ctx, `DELETE FROM labels WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	s.emit("label.removed", map[string]string{"id": id})
	for _, c := range chats {
		_, _ = s.emitChat(ctx, c)
	}
	return nil
}

// SetChatLabels replaces the labels of a chat.
func (s *Store) SetChatLabels(ctx context.Context, chatID string, labels []string) (*model.Chat, error) {
	if _, err := s.getChatW(ctx, chatID); err != nil {
		return nil, err
	}
	labels = slices.Compact(slices.Sorted(slices.Values(labels)))
	tx, err := s.w.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `DELETE FROM chat_labels WHERE chat_id = ?`, chatID); err != nil {
		return nil, err
	}
	for _, l := range labels {
		if _, err = tx.ExecContext(ctx, `INSERT INTO chat_labels (chat_id, label_id) SELECT ?, id FROM labels WHERE id = ?`, chatID, l); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.emitChat(ctx, chatID)
}
