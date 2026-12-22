package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/IAMichan/atrium/core/internal/model"
)

// The tools for the chats. The core checks what the user allows, these only pass it on.

// number takes 20 as well as "20": models write both.
type number int

func (n *number) UnmarshalJSON(b []byte) error {
	text := strings.Trim(string(b), `"`)
	if text == "" || text == "null" {
		return nil
	}
	f, err := strconv.ParseFloat(text, 64)
	*n = number(f)
	return err
}

type chatInput struct {
	ChatID       string `json:"chat_id"`
	MessageID    string `json:"message_id"`
	PersonID     string `json:"person_id"`
	Person       string `json:"person"`
	Query        string `json:"query"`
	Filter       string `json:"filter"`
	From         string `json:"from"`
	In           string `json:"in"`
	Has          string `json:"has"`
	Before       string `json:"before"`
	After        string `json:"after"`
	Cursor       string `json:"cursor"`
	Text         string `json:"text"`
	Emoji        string `json:"emoji"`
	Path         string `json:"path"`
	FileID       string `json:"file_id"`
	RemindAt     string `json:"remind_at"`
	Limit        number `json:"limit"`
	SinceMinutes number `json:"since_minutes"`
	Remove       bool   `json:"remove"`
	Archived     *bool  `json:"archived"`
	IncludeMine  bool   `json:"include_mine"`
	Read         bool   `json:"read"`
}

type prop struct {
	kind, help string
	enum       []string
}

func props(required []string, list map[string]prop) map[string]any {
	p := map[string]any{}
	for name, d := range list {
		v := map[string]any{"type": d.kind, "description": d.help}
		if d.enum != nil {
			v["enum"] = d.enum
		}
		p[name] = v
	}
	s := map[string]any{"type": "object", "properties": p, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func text(help string) prop { return prop{kind: "string", help: help} }

// query makes "?a=b" of what is filled in.
func query(pairs ...string) string {
	v := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] != "" && pairs[i+1] != "0" {
			v.Set(pairs[i], pairs[i+1])
		}
	}
	if len(v) == 0 {
		return ""
	}
	return "?" + v.Encode()
}

func (n number) String() string { return strconv.Itoa(int(n)) }

const (
	chatHelp    = "The id of the chat, from list_chats."
	messageHelp = "The id of the message."
	timeHelp    = "2026-12-31 or 2026-12-31T18:00, in the user's time."
	writes      = " The user may have to confirm it in Atrium first; then the answer is a request, see check_request."
)

func write(kind string) func(context.Context, *client, toolInput) (any, error) {
	return func(ctx context.Context, c *client, in toolInput) (any, error) {
		return c.call(ctx, "POST", "/messages", Message{
			Kind: kind, ChatID: in.ChatID, MessageID: in.MessageID, Text: in.Text, Emoji: in.Emoji, Remove: in.Remove,
			Path: in.Path, AccountID: in.AccountID, PersonID: in.PersonID,
		})
	}
}

var chatTools = []tool{
	{
		Name: "list_chats", Title: "List or find chats",
		Description: "The chats of all networks, newest first, with the last message. Give a query to find a chat by the name of a person or group.",
		InputSchema: props(nil, map[string]prop{
			"query":   text("Part of a name. Without it you get the list of the filter."),
			"filter":  {kind: "string", help: "Which list. Default inbox.", enum: []string{"inbox", "unread", "later", "archived", "all"}},
			"network": text("Only this network, such as whatsapp."),
			"limit":   {kind: "integer", help: "Default 30, at most 200."},
			"cursor":  text("next_cursor of the page before."),
		}), Annotations: hints(true, false),
		run: func(ctx context.Context, c *client, in toolInput) (any, error) {
			return c.call(ctx, "GET", "/chats"+query("q", in.Query, "filter", in.Filter, "network", in.Network, "limit", in.Limit.String(), "cursor", in.Cursor), nil)
		},
	},
	{
		Name: "read_chat", Title: "Read a chat",
		Description: "The messages of one chat, oldest first, ending with the newest. Does not mark anything as read.",
		InputSchema: props([]string{"chat_id"}, map[string]prop{
			"chat_id": text(chatHelp),
			"limit":   {kind: "integer", help: "Default 30, at most 200."},
			"before":  text("Only older messages: older_before of the answer before, or " + timeHelp),
		}), Annotations: hints(true, false),
		run: func(ctx context.Context, c *client, in toolInput) (any, error) {
			if in.ChatID == "" {
				return nil, errors.New("chat_id is missing")
			}
			return c.call(ctx, "GET", "/chats/"+url.PathEscape(in.ChatID)+"/messages"+query("limit", in.Limit.String(), "before", in.Before), nil)
		},
	},
	{
		Name: "recent_messages", Title: "Recent messages",
		Description: "What came in lately on all networks, newest first, with the chat it is in. Use it for \"did anyone reply\" and \"what did I miss\".",
		InputSchema: props(nil, map[string]prop{
			"since_minutes": {kind: "integer", help: "How far back. Default 180."},
			"include_mine":  {kind: "boolean", help: "Also what the user sent."},
			"limit":         {kind: "integer", help: "Default 50, at most 200."},
		}), Annotations: hints(true, false),
		run: func(ctx context.Context, c *client, in toolInput) (any, error) {
			if in.SinceMinutes <= 0 {
				in.SinceMinutes = 180
			}
			if in.Limit <= 0 {
				in.Limit = 50
			}
			return c.call(ctx, "GET", "/messages"+query("minutes", in.SinceMinutes.String(), "limit", in.Limit.String(), "incoming", strconv.FormatBool(!in.IncludeMine)), nil)
		},
	},
	{
		Name: "search_messages", Title: "Search messages",
		Description: "Searches the text of all messages on this computer, newest first. It looks for words, not for meaning: use a few separate words. All filters can be combined, also without a query.",
		InputSchema: props(nil, map[string]prop{
			"query":   text("Words that are in the message."),
			"from":    text("\"me\", or part of the name of the sender."),
			"in":      text("A network, or part of the name of a chat."),
			"chat_id": text("Only this chat."),
			"has":     {kind: "string", help: "Only messages with this.", enum: []string{"photo", "video", "audio", "file", "link"}},
			"after":   text(timeHelp),
			"before":  text(timeHelp),
			"limit":   {kind: "integer", help: "Default 30, at most 200."},
		}), Annotations: hints(true, false),
		run: func(ctx context.Context, c *client, in toolInput) (any, error) {
			return c.call(ctx, "GET", "/messages"+query("q", in.Query, "from", in.From, "in", in.In, "chat_id", in.ChatID, "has", in.Has, "after", in.After, "before", in.Before, "limit", in.Limit.String()), nil)
		},
	},
	{
		Name: "save_file", Title: "Get a file from a message",
		Description: "Saves a photo or file of a message in a temporary folder and returns its path, so you can open it.",
		InputSchema: props([]string{"file_id"}, map[string]prop{"file_id": text("The id in \"files\" of a message.")}),
		Annotations: hints(true, false),
		run:         func(ctx context.Context, c *client, in toolInput) (any, error) { return c.saveFile(ctx, in.FileID) },
	},
	{
		Name: "send_message", Title: "Send a message",
		Description: "Sends a text message as the user." + writes,
		InputSchema: props([]string{"chat_id", "text"}, map[string]prop{
			"chat_id": text(chatHelp), "text": text("The message, as the user would write it."),
			"message_id": text("Optional: the message this replies to."),
		}), Annotations: hints(false, true), run: write(KindSend),
	},
	{
		Name: "send_file", Title: "Send a file",
		Description: "Sends a file of this computer as the user." + writes,
		InputSchema: props([]string{"chat_id", "path"}, map[string]prop{
			"chat_id": text(chatHelp), "path": text("The full path of the file."), "text": text("Optional: a caption."),
			"message_id": text("Optional: the message this replies to."),
		}), Annotations: hints(false, true), run: write(KindFile),
	},
	{
		Name: "react", Title: "React to a message",
		Description: "Puts an emoji of the user under a message, or takes it away." + writes,
		InputSchema: props([]string{"message_id", "emoji"}, map[string]prop{
			"message_id": text(messageHelp), "emoji": text("One emoji."), "remove": {kind: "boolean", help: "Take the reaction away."},
		}), Annotations: hints(false, true), run: write(KindReact),
	},
	{
		Name: "edit_message", Title: "Edit a message",
		Description: "Changes the text of a message the user sent." + writes,
		InputSchema: props([]string{"message_id", "text"}, map[string]prop{"message_id": text(messageHelp), "text": text("The whole new text.")}),
		Annotations: hints(false, true), run: write(KindEdit),
	},
	{
		Name: "delete_message", Title: "Delete a message",
		Description: "Removes a message the user sent, for everyone. This cannot be undone." + writes,
		InputSchema: props([]string{"message_id"}, map[string]prop{"message_id": text(messageHelp)}),
		Annotations: hints(false, true), run: write(KindDelete),
	},
	{
		Name: "forward_message", Title: "Forward a message",
		Description: "Sends a copy of a message, with its files, to another chat on any network." + writes,
		InputSchema: props([]string{"message_id", "chat_id"}, map[string]prop{"message_id": text(messageHelp), "chat_id": text("The chat it goes to.")}),
		Annotations: hints(false, true), run: write(KindForward),
	},
	{
		Name: "update_chat", Title: "Archive, mark as read or remind",
		Description: "Changes how a chat shows in Atrium. Nobody else sees this, also not that it was read.",
		InputSchema: props([]string{"chat_id"}, map[string]prop{
			"chat_id": text(chatHelp), "archived": {kind: "boolean", help: "Archive it, or bring it back."},
			"read":      {kind: "boolean", help: "Mark it as read."},
			"remind_at": text("Hide it until then: " + timeHelp),
		}), Annotations: hints(false, false),
		run: func(ctx context.Context, c *client, in toolInput) (any, error) {
			if in.ChatID == "" {
				return nil, errors.New("chat_id is missing")
			}
			body := map[string]any{"read": in.Read}
			if in.Archived != nil {
				body["archived"] = *in.Archived
			}
			if in.RemindAt != "" {
				body["remind_at"] = in.RemindAt
			}
			return c.call(ctx, "PATCH", "/chats/"+url.PathEscape(in.ChatID), body)
		},
	},
	{
		Name: "find_person", Title: "Find someone to write to",
		Description: "Looks someone up on a network, for a first message. Give a phone number, username or email address, or a name on networks that can search.",
		InputSchema: props([]string{"account_id", "person"}, map[string]prop{"account_id": text(accountIDHelp), "person": text("A phone number with country code, username, email address or name.")}),
		Annotations: hints(true, false),
		run: func(ctx context.Context, c *client, in toolInput) (any, error) {
			base := "/accounts/" + url.PathEscape(in.AccountID) + "/people"
			found, err := c.call(ctx, "POST", base+"/find", map[string]string{"identifier": in.Person})
			if err == nil {
				return found, nil
			}
			if people, searchErr := c.call(ctx, "GET", base+query("q", in.Person), nil); searchErr == nil {
				return people, nil
			}
			return nil, err
		},
	},
	{
		Name: "start_chat", Title: "Start a chat",
		Description: "Opens a chat with someone found with find_person and returns it. It sends nothing yet." + writes,
		InputSchema: props([]string{"account_id", "person_id"}, map[string]prop{"account_id": text(accountIDHelp), "person_id": text("The id from find_person.")}),
		Annotations: hints(false, false), run: write(KindChat),
	},
}

// saveFile puts a file in a folder that only this user can read.
func (c *client) saveFile(ctx context.Context, id string) (any, error) {
	if id == "" {
		return nil, errors.New("file_id is missing. A file without an id is not on this computer yet: open the message in Atrium first")
	}
	res, err := c.do(ctx, "GET", "/media/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		var failure struct{ Error struct{ Message string } }
		_ = json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&failure)
		return nil, errors.New("Atrium did not give this file: " + failure.Error.Message)
	}
	dir := filepath.Join(os.TempDir(), "atrium-agent")
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	cleanOld(dir)
	name := "file"
	if _, p, perr := mime.ParseMediaType(res.Header.Get("Content-Disposition")); perr == nil && p["filename"] != "" {
		name = model.CleanFileName(p["filename"])
	} else if ext, _ := mime.ExtensionsByType(res.Header.Get("Content-Type")); len(ext) > 0 {
		name += ext[len(ext)-1]
	}
	out, err := os.CreateTemp(dir, "*-"+strings.ReplaceAll(name, "*", "_"))
	if err != nil {
		return nil, err
	}
	size, err := io.Copy(out, res.Body)
	if err = errors.Join(err, out.Close()); err != nil {
		_ = os.Remove(out.Name())
		return nil, fmt.Errorf("could not save the file: %w", err)
	}
	return map[string]any{"path": out.Name(), "size": size}, nil
}

// cleanOld removes what was saved here more than a day ago.
func cleanOld(dir string) {
	list, _ := os.ReadDir(dir)
	for _, e := range list {
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() && time.Since(info.ModTime()) > 24*time.Hour {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
