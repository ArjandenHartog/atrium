// Package upload turns a file the user attaches into a stored attachment.
package upload

import (
	"bytes"
	"context"
	"mime"
	"path/filepath"
	"strings"

	"github.com/IAMichan/atrium/core/internal/media"
	"github.com/IAMichan/atrium/core/internal/model"
	"github.com/IAMichan/atrium/core/internal/store"
	"github.com/IAMichan/atrium/core/internal/voice"
)

// Save puts a file in the media store. Voice recordings from the app are
// changed to Ogg on the way, which is what the networks play as voice.
func Save(ctx context.Context, st *store.Store, md *media.Store, up model.Upload) (*model.Attachment, error) {
	att := &model.Attachment{
		ID: up.MediaID, Name: up.Name, Mime: up.Mime, Size: up.Size, Width: up.Width, Height: up.Height,
		DurationMS: up.DurationMS, Voice: up.Voice, Waveform: up.Waveform,
	}
	if up.MediaID != "" { // already stored: a forward, or a sticker used again
		meta, err := st.GetMediaMeta(ctx, up.MediaID)
		if err != nil {
			return nil, err
		}
		att.Mime, att.Size, att.Name = meta.Mime, meta.Size, first(up.Name, meta.Name)
		att.Kind = kind(up, att.Mime)
		return att, nil
	}
	if att.Mime == "" || att.Mime == "application/octet-stream" {
		if t := mime.TypeByExtension(strings.ToLower(filepath.Ext(up.Name))); t != "" {
			att.Mime = t
		}
	}
	var err error
	if att.ID, att.Size, err = md.PutFile(up.Path); err != nil {
		return nil, err
	}
	if up.Voice && strings.HasPrefix(att.Mime, "audio/webm") {
		raw, err := md.Read(att.ID)
		if err != nil {
			return nil, err
		}
		var ogg bytes.Buffer
		length, err := voice.WebMToOgg(raw, &ogg)
		if err != nil {
			return nil, err
		}
		if att.ID, att.Size, err = md.Put(&ogg); err != nil {
			return nil, err
		}
		att.Mime, att.Name, att.DurationMS = "audio/ogg; codecs=opus", "Voice message.ogg", int(length.Milliseconds())
	}
	att.Kind = kind(up, att.Mime)
	return att, st.PutMediaMeta(ctx, store.MediaMeta{ID: att.ID, Mime: att.Mime, Name: att.Name, Size: att.Size})
}

func kind(up model.Upload, mimeType string) string {
	if up.Sticker {
		return "sticker"
	}
	return model.AttachmentKind(mimeType)
}

func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
