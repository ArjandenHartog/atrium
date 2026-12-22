package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const usage = `atrium: your chats from the command line. Atrium has to be open.

  atrium accounts                          your accounts and whether they are connected
  atrium chats [unread|archived|later|all] the list of chats
  atrium find <name>                       find a chat
  atrium read <chat> [number]              the last messages of a chat
  atrium recent [minutes]                  what came in on all networks (180 minutes)
  atrium search <words>                    search all messages
  atrium save <file-id>                    save a file of a message, prints the path

  atrium send <chat> <text>                send a message
  atrium reply <message-id> <text>         reply to a message
  atrium file <chat> <path> [text]         send a file
  atrium react <message-id> <emoji>        react to a message
  atrium archive <chat>                    archive a chat
  atrium done <chat>                       mark a chat as read; others are not told

  atrium tool <name> [json]                call any tool of the MCP server
  atrium mcp                               serve the tools to an AI agent

<chat> is an id or the full name of a chat. Add --json for the raw answer and the ids.
What is allowed is up to you: Settings, Accounts, AI agents.`

type cli struct {
	ctx  context.Context
	c    *client
	out  io.Writer
	err  io.Writer
	json bool
}

var errUsage = errors.New("usage")

// RunCLI runs one command and returns the exit code. dir is the folder with the access file.
func RunCLI(ctx context.Context, dir string, args []string, out, errOut io.Writer) int {
	c := &cli{ctx: ctx, c: &client{dir: dir}, out: out, err: errOut}
	rest := make([]string, 0, len(args))
	for i, a := range args {
		if a == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if a == "--json" {
			c.json = true
			continue
		}
		rest = append(rest, a)
	}
	if len(rest) == 0 || rest[0] == "help" || rest[0] == "--help" || rest[0] == "-h" {
		_, _ = fmt.Fprintln(out, usage)
		return 0
	}
	switch err := c.run(rest[0], rest[1:]); {
	case errors.Is(err, errUsage):
		_, _ = fmt.Fprintln(errOut, usage)
		return 2
	case err != nil:
		_, _ = fmt.Fprintln(errOut, "atrium:", plain(err.Error()))
		return 1
	}
	return 0
}

func (c *cli) run(name string, args []string) error {
	arg := func(i int) string {
		if i < len(args) {
			return args[i]
		}
		return ""
	}
	tail := func(from int) string {
		if from >= len(args) {
			return ""
		}
		return strings.Join(args[from:], " ")
	}
	need := map[string]int{"find": 1, "read": 1, "search": 1, "save": 1, "send": 2, "reply": 2, "file": 2, "react": 2, "archive": 1, "done": 1, "tool": 1}
	if len(args) < need[name] {
		return errUsage
	}
	switch name {
	case "accounts":
		return c.show("list_accounts", nil)
	case "chats":
		return c.show("list_chats", map[string]any{"filter": arg(0)})
	case "find":
		return c.show("list_chats", map[string]any{"query": tail(0)})
	case "read":
		id, err := c.chat(arg(0), false)
		if err != nil {
			return err
		}
		return c.show("read_chat", map[string]any{"chat_id": id, "limit": arg(1)})
	case "recent":
		return c.show("recent_messages", map[string]any{"since_minutes": arg(0)})
	case "search":
		return c.show("search_messages", map[string]any{"query": tail(0)})
	case "save":
		return c.show("save_file", map[string]any{"file_id": arg(0)})
	case "send", "file", "archive", "done":
		id, err := c.chat(arg(0), true)
		if err != nil {
			return err
		}
		switch name {
		case "send":
			return c.show("send_message", map[string]any{"chat_id": id, "text": tail(1)})
		case "archive":
			return c.show("update_chat", map[string]any{"chat_id": id, "archived": true})
		case "done":
			return c.show("update_chat", map[string]any{"chat_id": id, "read": true})
		}
		path, err := filepath.Abs(arg(1))
		if err != nil {
			return err
		}
		return c.show("send_file", map[string]any{"chat_id": id, "path": path, "text": tail(2)})
	case "reply":
		return c.show("send_message", map[string]any{"message_id": arg(0), "text": tail(1)})
	case "react":
		return c.show("react", map[string]any{"message_id": arg(0), "emoji": arg(1)})
	case "tool":
		c.json = true
		in := map[string]any{}
		if raw := tail(1); raw != "" {
			if err := json.Unmarshal([]byte(raw), &in); err != nil {
				return errors.New("the arguments are not JSON")
			}
		}
		return c.show(arg(0), in)
	}
	return errUsage
}

// call uses a tool, the same way an agent does.
func (c *cli) call(name string, in map[string]any) (json.RawMessage, error) {
	raw, _ := json.Marshal(map[string]any{"name": name, "arguments": in})
	out, fail := callTool(c.ctx, c.c, raw)
	if fail != nil {
		return nil, errors.New(fail.Message)
	}
	res := out.(map[string]any)
	said := res["content"].([]map[string]string)[0]["text"]
	if res["isError"].(bool) {
		return nil, errors.New(said)
	}
	return json.RawMessage(said), nil
}

// chat turns a name into an id. For writing only an exact name counts: "Jan" is not "Janneke".
func (c *cli) chat(name string, exact bool) (string, error) {
	if raw, err := c.c.call(c.ctx, "GET", "/chats"+query("q", name), nil); err != nil {
		return "", err
	} else {
		var list struct {
			Chats []struct{ ID, Title, Network string }
		}
		b, _ := json.Marshal(raw)
		_ = json.Unmarshal(b, &list)
		same := list.Chats[:0:0]
		for _, chat := range list.Chats {
			if strings.EqualFold(chat.Title, name) {
				same = append(same, chat)
			}
		}
		if len(same) == 0 && !exact {
			same = list.Chats
		}
		if len(same) == 1 {
			return same[0].ID, nil
		}
		if len(same) == 0 {
			same = list.Chats
		}
		if len(same) > 0 {
			lines := []string{"which chat do you mean? Use the id:"}
			for _, chat := range same {
				lines = append(lines, "  "+chat.ID+"  "+chat.Title+" ("+chat.Network+")")
			}
			return "", errors.New(strings.Join(lines, "\n"))
		}
	}
	return name, nil // an id; the core says so when it is not
}

func (c *cli) show(name string, in map[string]any) error {
	raw, err := c.call(name, in)
	if err != nil {
		return err
	}
	var v struct {
		ID, Action, Status, Error, Path string
		Chats                           []struct {
			ID, Title, Network string
			Unread             int
			LastActivity       string `json:"last_activity"`
			LastMessage        string `json:"last_message"`
		}
		Messages []struct {
			ID, Chat, Time, From, Text, Kind string
			Files                            []struct{ ID, Kind, Name string }
			Deleted                          bool
		}
	}
	_ = json.Unmarshal(raw, &v)
	// Something the user has to confirm: wait for that here.
	for v.Action == ActionMessage && (v.Status == StatusWaiting || v.Status == StatusAccepted) {
		_, _ = fmt.Fprintln(c.err, "Confirm it in Atrium…")
		if raw, err = c.call("check_request", map[string]any{"request_id": v.ID}); err != nil {
			return err
		}
		v.Status = ""
		_ = json.Unmarshal(raw, &v)
	}
	if v.Action == ActionMessage && v.Status != StatusDone {
		return errors.New(strings.TrimSpace(v.Status + " " + v.Error))
	}
	if c.json {
		_, err = fmt.Fprintln(c.out, string(raw))
		return err
	}
	line := func(format string, args ...any) { _, _ = fmt.Fprintf(c.out, format+"\n", args...) }
	switch {
	case name == "list_accounts":
		var accounts []struct {
			ID, Network, State string
			DisplayName        string `json:"display_name"`
			CustomName         string `json:"custom_name"`
		}
		_ = json.Unmarshal(raw, &accounts)
		for _, a := range accounts {
			if a.CustomName != "" {
				a.DisplayName = a.CustomName
			}
			line("%-12s %-14s %s", a.Network, a.State, plain(a.DisplayName))
		}
	case v.Path != "":
		line("%s", v.Path)
	case strings.Contains(string(raw[:min(len(raw), 12)]), `"chats"`):
		for _, chat := range v.Chats {
			unread := ""
			if chat.Unread > 0 {
				unread = " [" + strconv.Itoa(chat.Unread) + "]"
			}
			line("%s  %s%s (%s)\n             %s", shortTime(chat.LastActivity), plain(chat.Title), unread, chat.Network, plain(chat.LastMessage))
		}
	case name == "read_chat" || name == "recent_messages" || name == "search_messages":
		for _, m := range v.Messages {
			where := ""
			if m.Chat != "" && m.Chat != m.From {
				where = " (" + plain(m.Chat) + ")"
			}
			said := plain(m.Text)
			for _, f := range m.Files {
				said = strings.TrimSpace(said + " [" + f.Kind + " " + plain(f.Name) + " " + f.ID + "]")
			}
			if m.Deleted {
				said = "(deleted)"
			} else if said == "" {
				said = "(" + m.Kind + ")"
			}
			line("%s  %s%s: %s", shortTime(m.Time), plain(m.From), where, said)
		}
	default:
		line("OK")
	}
	return nil
}

func shortTime(value string) string {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return "           "
	}
	return t.Format("02-01 15:04")
}

// plain makes text from others safe for a terminal: no control codes, line breaks indented.
func plain(s string) string {
	s = strings.ReplaceAll(s, "\n", "\n             ")
	return strings.Map(func(r rune) rune {
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) {
			return -1
		}
		return r
	}, s)
}
