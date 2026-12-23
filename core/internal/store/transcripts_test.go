package store

import (
	"context"
	"errors"
	"testing"

	"github.com/IAMichan/atrium/core/internal/model"
)

func TestTranscripts(t *testing.T) {
	s, ctx := open(t), context.Background()
	chat := dm(t, s, "whatsapp", "bob", "Bob").ID
	voice := model.Attachment{ID: "v1", Kind: "audio", Voice: true}
	insert := func(id, text string, atts ...model.Attachment) {
		t.Helper()
		add(t, s, NewMessage{ID: id, ChatID: chat, SenderID: "bob", Text: text, Attachments: atts})
	}
	insert("m1", "", voice)
	insert("m2", "de koffie staat klaar")
	found := func(q string) int {
		t.Helper()
		list, err := s.SearchMessages(ctx, SearchQuery{Text: q})
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}

	m, err := s.SetTranscript(ctx, "m1", "v1", "Zal ik koffie meenemen naar het café?")
	if err != nil || m.Attachments[0].Transcript == nil {
		t.Fatalf("not kept: %+v %v", m, err)
	}
	if n := found("cafe"); n != 1 {
		t.Errorf("a word in the voice message: %d hits", n)
	}
	if n := found("koffie"); n != 2 {
		t.Errorf("a word in both: %d hits", n)
	}

	// Another text takes its place, also in the search.
	if _, err = s.SetTranscript(ctx, "m1", "v1", ""); err != nil {
		t.Fatal(err)
	}
	if n := found("cafe"); n != 0 {
		t.Errorf("the earlier text is still found: %d hits", n)
	}
	if m, err = s.GetMessage(ctx, "m1"); err != nil || m.Attachments[0].Transcript == nil || *m.Attachments[0].Transcript != "" {
		t.Errorf("no speech is an answer too: %+v %v", m, err)
	}

	for _, c := range [][2]string{{"m1", "other"}, {"m2", "v1"}, {"nothing", "v1"}} {
		if _, err = s.SetTranscript(ctx, c[0], c[1], "x"); !errors.Is(err, ErrNotFound) {
			t.Errorf("%v: %v", c, err)
		}
	}

	// Nothing of it stays when the message is deleted, or is gone from the database.
	left := func() (n int) {
		_ = s.r.QueryRowContext(ctx, `SELECT count(*) FROM transcripts`).Scan(&n)
		return n
	}
	_, _ = s.SetTranscript(ctx, "m1", "v1", "geheim")
	if _, err = s.MarkMessageDeleted(ctx, "m1"); err != nil {
		t.Fatal(err)
	}
	if left() != 0 || found("geheim") != 0 {
		t.Error("the text of a deleted message is still here")
	}
	insert("m3", "", voice)
	_, _ = s.SetTranscript(ctx, "m3", "v1", "geheim")
	if _, err = s.DeleteMessagesBefore(ctx, chat, now()+1000); err != nil {
		t.Fatal(err)
	}
	if left() != 0 || found("geheim") != 0 {
		t.Error("the text of a removed message is still here")
	}
}
