package store

import (
	"context"
	"encoding/json"

	"github.com/IAMichan/atrium/core/internal/model"
)

// SetAttachments replaces the attachments of a message, for example when a file that was not
// downloaded the first time arrives after a retry.
func (s *Store) SetAttachments(ctx context.Context, id string, atts []model.Attachment) (*model.Message, error) {
	raw, err := json.Marshal(stripURLs(atts))
	if err != nil {
		return nil, err
	}
	res, err := s.w.ExecContext(ctx, `UPDATE messages SET attachments = ? WHERE id = ? AND deleted = 0`, string(raw), id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return s.emitMessage(ctx, id)
}

// FillNotice puts the real content in place of a line that stood in for it, such as "asked your
// phone for this file". It is no edit by a person: nothing is kept as the earlier text and the
// message does not say "edited". False when the message is not such a line.
func (s *Store) FillNotice(ctx context.Context, id, kind, text, html string, atts []model.Attachment) (bool, error) {
	raw := "[]"
	if len(atts) > 0 {
		b, err := json.Marshal(stripURLs(atts))
		if err != nil {
			return false, err
		}
		raw = string(b)
	}
	res, err := s.w.ExecContext(ctx, `
		UPDATE messages SET kind = ?, text = ?, html = ?, attachments = ?, edited_at = 0
		WHERE id = ? AND kind = 'notice' AND deleted = 0`, kind, text, html, raw, id)
	if err != nil {
		return false, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return false, nil
	}
	if _, err = s.w.ExecContext(ctx, `DELETE FROM message_edits WHERE message_id = ?`, id); err != nil {
		return false, err
	}
	m, err := s.emitMessage(ctx, id)
	if err != nil {
		return false, err
	}
	_, _ = s.emitChat(ctx, m.ChatID)
	return true, nil
}

// EmptiedNotices lists the messages where a file came in later but an earlier version of Atrium
// kept only its (often empty) text.
func (s *Store) EmptiedNotices(ctx context.Context) ([]string, error) {
	rows, err := s.r.QueryContext(ctx, `
		SELECT DISTINCT m.id FROM message_edits e JOIN messages m ON m.id = e.message_id
		WHERE m.kind = 'notice' AND m.deleted = 0 AND e.text LIKE 'Old %. Media will be requested from your phone%'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// UnclearNotices gives the lines of connectors that an earlier version stored as they came, by
// message ID. The search index finds them.
func (s *Store) UnclearNotices(ctx context.Context) map[string]string {
	rows, err := s.r.QueryContext(ctx, `
		SELECT id, text FROM messages
		WHERE rowid IN (SELECT rowid FROM messages_fts
				WHERE messages_fts MATCH '"Failed to bridge" OR "Media will be requested" OR "received a one-time passcode"')
			AND kind = 'notice' AND deleted = 0`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, text string
		if rows.Scan(&id, &text) == nil {
			out[id] = text
		}
	}
	return out
}
