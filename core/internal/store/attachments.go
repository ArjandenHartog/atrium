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
