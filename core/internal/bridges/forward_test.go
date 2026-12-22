package bridges

import (
	"encoding/json"
	"testing"

	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

func message(t *testing.T, raw string) *event.MessageEventContent {
	t.Helper()
	var mc event.MessageEventContent
	if err := json.Unmarshal([]byte(raw), &mc); err != nil {
		t.Fatal(err)
	}
	return &mc
}

func TestForwardWrapper(t *testing.T) {
	mc := message(t, `{"msgtype":"m.text","body":"↷ Forwarded message\nParking is closed on Sunday",
		"org.matrix.msc4553.forwarded":{"sender":"@whatsapp_31612345678:example.org","content":{"msgtype":"m.text","body":"Parking is closed on Sunday"}},
		"m.mentions":{"user_ids":["@me:example.org"]}}`)
	got := extractForward(mc, func(u string) string {
		if u == "@whatsapp_31612345678:example.org" {
			return "Lisa de Wit"
		}
		return ""
	})
	if got == nil || got.Forwarded.From != "Lisa de Wit" {
		t.Fatalf("forward = %+v", got)
	}
	if got.Content.Body != "Parking is closed on Sunday" {
		t.Errorf("body = %q", got.Content.Body)
	}
	if got.Content.Mentions == nil || got.Content.Mentions.UserIDs[0] != id.UserID("@me:example.org") {
		t.Errorf("mentions of the wrapper are lost: %+v", got.Content.Mentions)
	}
}

func TestForwardWrapperUnknownSenderUsesRoomName(t *testing.T) {
	mc := message(t, `{"msgtype":"m.text","body":"x","org.matrix.msc4553.forwarded":{"room_name":"Sunday football","content":{"msgtype":"m.text","body":"Nine in"}}}`)
	got := extractForward(mc, func(string) string { return "" })
	if got == nil || got.Forwarded.From != "Sunday football" || got.Content.Body != "Nine in" {
		t.Fatalf("forward = %+v", got)
	}
}

func TestForwardTelegramHeader(t *testing.T) {
	mc := message(t, `{"msgtype":"m.text","body":"Forwarded message from Jonas Lind\n> Free to a good home:\n> two bookcases",
		"format":"org.matrix.custom.html","formatted_body":"<blockquote data-telegram-forward><b>Forwarded message from Jonas Lind</b><br>Free to a good home:<br>two <b>bookcases</b></blockquote>"}`)
	got := extractForward(mc, nil)
	if got == nil || got.Forwarded.From != "Jonas Lind" {
		t.Fatalf("forward = %+v", got)
	}
	if got.Content.Body != "Free to a good home:\ntwo bookcases" {
		t.Errorf("body = %q", got.Content.Body)
	}
}

func TestForwardTelegramUnknownSource(t *testing.T) {
	got := extractForward(message(t, `{"msgtype":"m.text","body":"Forwarded message from unknown source\n> hello"}`), nil)
	if got == nil || got.Forwarded.From != "" || got.Content.Body != "hello" {
		t.Fatalf("forward = %+v", got)
	}
}

func TestOrdinaryMessageIsNotForwarded(t *testing.T) {
	for _, raw := range []string{
		`{"msgtype":"m.text","body":"Hello there"}`,
		`{"msgtype":"m.text","body":"I read: Forwarded message from nobody"}`,
	} {
		if got := extractForward(message(t, raw), nil); got != nil {
			t.Errorf("%s: %+v", raw, got)
		}
	}
	if extractForward(nil, nil) != nil {
		t.Error("nil content")
	}
}

func TestCanSend(t *testing.T) {
	me, admin := id.UserID("@me:x"), id.UserID("@admin:x")
	announce := &event.PowerLevelsEventContent{
		EventsDefault: 50, UsersDefault: 0,
		Users:  map[id.UserID]int{admin: 100},
		Events: map[string]int{event.EventReaction.Type: 0},
	}
	if canSend(announce, me, event.EventMessage) {
		t.Error("a member must not write in an announcement group")
	}
	if !canSend(announce, me, event.EventReaction) {
		t.Error("reactions stay open")
	}
	if !canSend(announce, admin, event.EventMessage) {
		t.Error("an admin may write")
	}
	if !canSend(nil, me, event.EventMessage) {
		t.Error("a room without power levels is open")
	}
	if !canSend(&event.PowerLevelsEventContent{}, me, event.EventMessage) {
		t.Error("default levels are open")
	}
}
