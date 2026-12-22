// Package richtext reads the light formatting people type in chats and turns
// it into the HTML that connectors translate for their network.
package richtext

import (
	"html"
	"regexp"
	"strings"

	"github.com/IAMichan/atrium/core/internal/model"
)

var (
	block  = regexp.MustCompile("(?s)```\\n?(.+?)\\n?```")
	inline = regexp.MustCompile("`([^`\\n]+)`")

	// The markers must touch the text on the inside and stand free on the
	// outside, so "2*3*4" and "some_file_name" stay as they are.
	styles = []struct {
		re  *regexp.Regexp
		tag string
	}{
		{regexp.MustCompile(`(^|[\s(\x02])\*\*(\S|\S[^\n]*?\S)\*\*($|[\s).,!?:;\x02])`), "strong"},
		{regexp.MustCompile(`(^|[\s(\x02])\*(\S|\S[^*\n]*?\S)\*($|[\s).,!?:;\x02])`), "strong"},
		{regexp.MustCompile(`(^|[\s(\x02])_(\S|\S[^_\n]*?\S)_($|[\s).,!?:;\x02])`), "em"},
		{regexp.MustCompile(`(^|[\s(\x02])~~?(\S|\S[^~\n]*?\S)~~?($|[\s).,!?:;\x02])`), "del"},
	}
)

// Mention links a name in the text to an address the connector understands.
type Mention struct {
	Name string
	Link string
}

// Format returns the text without its markers and the matching HTML. The
// HTML is empty when there is nothing to format.
func Format(text string, mentions []Mention) (plain, formatted string) {
	var kept, keptPlain []string
	keep := func(asHTML, asPlain string) string {
		kept, keptPlain = append(kept, asHTML), append(keptPlain, asPlain)
		return "\x01" + string(rune(0xE000+len(kept)-1)) + "\x01"
	}
	src := strings.Map(func(r rune) rune {
		if r == 1 || r == 2 {
			return -1
		}
		return r
	}, text)
	src = block.ReplaceAllStringFunc(src, func(s string) string {
		code := block.FindStringSubmatch(s)[1]
		return keep("<pre><code>"+html.EscapeString(code)+"</code></pre>", code)
	})
	src = inline.ReplaceAllStringFunc(src, func(s string) string {
		return keep("<code>"+html.EscapeString(s[1:len(s)-1])+"</code>", s[1:len(s)-1])
	})
	for _, m := range mentions {
		if m.Name != "" && strings.Contains(src, "@"+m.Name) {
			src = strings.ReplaceAll(src, "@"+m.Name, keep(`<a href="`+html.EscapeString(m.Link)+`">`+html.EscapeString(m.Name)+`</a>`, "@"+m.Name))
		}
	}
	rich, bare := html.EscapeString(src), src
	for _, st := range styles {
		// Twice, because neighbours share the space between them.
		for range 2 {
			rich = st.re.ReplaceAllString(rich, "$1\x02<"+st.tag+">$2</"+st.tag+">\x02$3")
			bare = st.re.ReplaceAllString(bare, "$1\x02$2\x02$3")
		}
	}
	if len(kept) == 0 && !strings.Contains(rich, "\x02") {
		return text, ""
	}
	rich, bare = strings.ReplaceAll(rich, "\x02", ""), strings.ReplaceAll(bare, "\x02", "")
	rich = strings.ReplaceAll(rich, "\n", "<br>")
	for i := len(kept) - 1; i >= 0; i-- {
		key := "\x01" + string(rune(0xE000+i)) + "\x01"
		rich, bare = strings.ReplaceAll(rich, key, kept[i]), strings.ReplaceAll(bare, key, keptPlain[i])
	}
	return bare, rich
}

// Mentions keeps only the people whose name is really in the text.
func Mentions(text string, in []model.Mention) []model.Mention {
	var out []model.Mention
	for _, m := range in {
		if m.PersonID != "" && m.Name != "" && strings.Contains(text, "@"+m.Name) {
			out = append(out, m)
		}
	}
	return out
}
