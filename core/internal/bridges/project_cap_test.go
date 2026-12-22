package bridges

import (
	"strings"
	"testing"
	"unicode/utf8"

	"maunium.net/go/mautrix/event"
)

func TestStoredTextIsCappedAndSaysSo(t *testing.T) {
	long := strings.Repeat("é", maxStoredText) // two bytes each: the cut falls inside a character
	got := capText(long)
	if len(got) > maxStoredText+len(textCutMark) || !utf8.ValidString(got) || !strings.HasSuffix(got, textCutMark) {
		t.Errorf("capped text: %d bytes, valid %v", len(got), utf8.ValidString(got))
	}
	if short := "hello"; capText(short) != short {
		t.Error("a short text must not change")
	}
	exact := strings.Repeat("a", maxStoredText)
	if capText(exact) != exact {
		t.Error("a text of exactly the cap must not change")
	}
}

func TestAnHTMLBodyOverTheCapIsLeftOutNotCutInTheMiddle(t *testing.T) {
	big := &event.MessageEventContent{Format: event.FormatHTML, FormattedBody: "<b>" + strings.Repeat("x", maxStoredText) + "</b>"}
	if safeHTML(big) != "" {
		t.Error("a formatted body over the cap was kept")
	}
	ok := &event.MessageEventContent{Format: event.FormatHTML, FormattedBody: "<b>hi</b>"}
	if safeHTML(ok) != "<b>hi</b>" {
		t.Error("a normal formatted body was dropped")
	}
}
