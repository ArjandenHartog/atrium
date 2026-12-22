package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/IAMichan/atrium/core/internal/media"
	"github.com/IAMichan/atrium/core/internal/model"
)

// mediaRetrier is implemented by the bridge manager. It is optional, so a backend without it
// (the demo) simply has nothing to retry.
type mediaRetrier interface {
	RetryMedia(ctx context.Context, messageID, ref string) (*model.Message, error)
}

// retryMedia fetches a file again that was not downloaded for lack of disk space. The same limits
// apply, so it can say "not enough room" again; nothing is deleted to make room.
func (s *Server) retryMedia(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Ref string `json:"ref"`
	}
	if err := decode(w, r, &in); err != nil {
		return nil, err
	}
	rt, ok := s.Backend.(mediaRetrier)
	if !ok {
		return nil, badRequest("Nothing to retry")
	}
	m, err := rt.RetryMedia(r.Context(), r.PathValue("id"), in.Ref)
	switch {
	case err == nil:
		return m, nil
	case errors.Is(err, media.ErrGone):
		return nil, &apiError{http.StatusGone, "gone", err.Error()}
	case errors.Is(err, media.ErrLowDisk), errors.Is(err, media.ErrTooLarge):
		return nil, tooLarge(err, s.Media.MaxFile())
	}
	return nil, err
}
