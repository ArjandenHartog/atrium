package store

import (
	"context"
	"testing"
	"time"
)

func TestUpsertIdentityNoopEmitsNothing(t *testing.T) {
	s, ctx := open(t), context.Background()
	in := IdentityInput{Network: "whatsapp", RemoteID: "bob", AccountID: "a1", Name: "Bob", Handle: "@bob"}
	if _, err := s.UpsertIdentity(ctx, in); err != nil {
		t.Fatal(err)
	}
	_, _, ch, cancel := s.hub.Subscribe(s.hub.Seq())
	defer cancel()
	// Same data, and data with empty fields (which never erase): nothing happens.
	for _, again := range []IdentityInput{in, {Network: "whatsapp", RemoteID: "bob"}} {
		if _, err := s.UpsertIdentity(ctx, again); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case e := <-ch:
		t.Fatalf("unexpected event %s", e.Type)
	case <-time.After(100 * time.Millisecond):
	}
	in.Name = "Robert"
	if _, err := s.UpsertIdentity(ctx, in); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-ch:
		if e.Type != "contact.updated" {
			t.Fatalf("got %s", e.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("a changed name must emit contact.updated")
	}
}
