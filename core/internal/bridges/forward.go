package bridges

import (
	"regexp"
	"strings"

	"maunium.net/go/mautrix/event"

	"github.com/IAMichan/atrium/core/internal/model"
)

// forwardInfo is what a connector tells about a forwarded message.
type forwardInfo struct {
	Forwarded *model.Forwarded
	// Content is the message without the "Forwarded" header the connector added.
	Content *event.MessageEventContent
}

var (
	// Telegram: "Forwarded message from Anouk\n> line one\n> line two".
	telegramForwardBody = regexp.MustCompile(`(?s)^Forwarded message from ([^\n]*)(?:\n+(.*))?$`)
	telegramForwardHTML = regexp.MustCompile(`(?s)<blockquote data-telegram-forward>(.*)</blockquote>\s*$`)
	unknownSources      = map[string]bool{"unknown source": true, "unknown user": true, "unknown chat": true, "unknown channel": true}
)

// extractForward recognises a forwarded message in the two ways connectors
// mark it: the standard wrapper (WhatsApp, Signal) and the header text that
// the Telegram connector writes. name turns the sender of a wrapped message
// into a name; it may return "". It returns nil for an ordinary message.
func extractForward(mc *event.MessageEventContent, name func(userID string) string) *forwardInfo {
	if mc == nil {
		return nil
	}
	if fwd := mc.MSC4553Forwarded; fwd != nil {
		inner := fwd.GetContent()
		if inner == nil {
			inner = mc
		}
		// The wrapper repeats what the original has, with a header above its text.
		// Media, location and previews come from the inner event when it has them.
		content := *inner
		if content.MsgType == "" {
			content.MsgType = mc.MsgType
		}
		if content.URL == "" && content.File == nil {
			content.URL, content.File, content.Info = mc.URL, mc.File, mc.Info
		}
		if content.GeoURI == "" {
			content.GeoURI = mc.GeoURI
		}
		if len(content.BeeperLinkPreviews) == 0 {
			content.BeeperLinkPreviews = mc.BeeperLinkPreviews
		}
		// A reply and the mentions belong to the message as it was sent here.
		content.RelatesTo = mc.RelatesTo
		if mc.Mentions != nil {
			content.Mentions = mc.Mentions
		}
		f := &model.Forwarded{}
		if fwd.Sender != "" && name != nil {
			f.From = name(string(fwd.Sender))
		}
		if f.From == "" {
			f.From = strings.TrimSpace(fwd.RoomName)
		}
		return &forwardInfo{Forwarded: f, Content: &content}
	}

	// Telegram writes the header into the text itself.
	body := telegramForwardBody.FindStringSubmatch(mc.Body)
	if body == nil || (mc.Format == event.FormatHTML && !strings.Contains(mc.FormattedBody, "data-telegram-forward") && !strings.HasPrefix(mc.FormattedBody, "Forwarded message from")) {
		return nil
	}
	from := strings.TrimSpace(body[1])
	f := &model.Forwarded{}
	if !unknownSources[from] {
		f.From = from
	}
	content := *mc
	var lines []string
	for _, l := range strings.Split(body[2], "\n") {
		lines = append(lines, strings.TrimPrefix(strings.TrimPrefix(l, ">"), " "))
	}
	content.Body = strings.TrimSpace(strings.Join(lines, "\n"))
	content.FormattedBody = ""
	content.Format = ""
	if m := telegramForwardHTML.FindStringSubmatch(mc.FormattedBody); m != nil {
		content.FormattedBody, content.Format = strings.TrimSpace(strings.TrimPrefix(m[1], "<br>")), event.FormatHTML
	}
	return &forwardInfo{Forwarded: f, Content: &content}
}
