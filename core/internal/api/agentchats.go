package api

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/IAMichan/atrium/core/internal/agent"
	"github.com/IAMichan/atrium/core/internal/media"
	"github.com/IAMichan/atrium/core/internal/model"
	"github.com/IAMichan/atrium/core/internal/store"
)

// The chats for AI agents. What an agent may do is a choice of the person (agent.Access.Chats), and
// it is checked here for every call, not in the program that the agent starts.

const (
	// An agent that runs wild is stopped after this many messages in a minute.
	agentBurst  = 15
	agentWindow = time.Minute
)

func (s *Server) agentChatRoutes(mux *http.ServeMux, route func(string, handlerFunc)) {
	need := func(level, pattern string, fn handlerFunc) {
		route(pattern, func(w http.ResponseWriter, r *http.Request) (any, error) {
			if err := s.agentMay(level); err != nil {
				return nil, err
			}
			return fn(w, r)
		})
	}
	need(agent.ChatsRead, "GET /v1/agent/chats", s.agentListChats)
	need(agent.ChatsRead, "GET /v1/agent/chats/{id}", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return briefChat(s.chat(r))
	})
	need(agent.ChatsRead, "GET /v1/agent/chats/{id}/messages", s.agentReadChat)
	need(agent.ChatsRead, "GET /v1/agent/messages", s.agentSearch)
	need(agent.ChatsAsk, "PATCH /v1/agent/chats/{id}", s.agentPatchChat)
	need(agent.ChatsAsk, "GET /v1/agent/accounts/{id}/people", s.searchPeople)
	need(agent.ChatsAsk, "POST /v1/agent/accounts/{id}/people/find", s.findPerson)
	need(agent.ChatsAsk, "POST /v1/agent/messages", s.agentWrite)
	mux.HandleFunc("GET /v1/agent/media/{id}", func(w http.ResponseWriter, r *http.Request) {
		if s.agentMay(agent.ChatsRead) != nil {
			writeError(w, http.StatusForbidden, "forbidden", "AI agents may not read chats")
			return
		}
		s.serveMedia(w, r)
	})
}

func (s *Server) agentMay(level string) error {
	if s.Agent.ChatsAllow(level) {
		return nil
	}
	what := "read chats"
	if level != agent.ChatsRead {
		what = "write in chats"
	}
	return &apiError{http.StatusForbidden, "forbidden", "AI agents may not " + what + ". Only the user can change that, in Atrium under Settings, Accounts, AI agents"}
}

// agentChat and agentMessage are short on purpose: an agent pays for every word it reads.
type agentChat struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Network      string `json:"network"`
	AccountID    string `json:"account_id"`
	Kind         string `json:"kind"`
	Unread       int    `json:"unread,omitempty"`
	Archived     bool   `json:"archived,omitempty"`
	Muted        bool   `json:"muted,omitempty"`
	ReadOnly     bool   `json:"read_only,omitempty"`
	Request      bool   `json:"request,omitempty"`
	LastActivity string `json:"last_activity,omitempty"`
	LastMessage  string `json:"last_message,omitempty"`
}

type agentMessage struct {
	ID        string      `json:"id"`
	Chat      string      `json:"chat,omitempty"`
	ChatID    string      `json:"chat_id,omitempty"`
	Time      string      `json:"time"`
	From      string      `json:"from"` // "me" for the user
	Text      string      `json:"text,omitempty"`
	Kind      string      `json:"kind,omitempty"`
	ReplyTo   string      `json:"reply_to,omitempty"`
	Files     []agentFile `json:"files,omitempty"`
	Reactions string      `json:"reactions,omitempty"`
	Edited    bool        `json:"edited,omitempty"`
	Deleted   bool        `json:"deleted,omitempty"`
	Status    string      `json:"status,omitempty"`
}

type agentFile struct {
	ID   string `json:"id,omitempty"` // empty while the file is not on this computer
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
	Size int64  `json:"size,omitempty"`
}

func agentTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return time.UnixMilli(ms).Format("2006-01-02T15:04:05Z07:00")
}

func briefChat(c *model.Chat, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return toAgentChat(c), nil
}

func toAgentChat(c *model.Chat) agentChat {
	out := agentChat{
		ID: c.ID, Title: c.Title, Network: c.Network, AccountID: c.AccountID, Kind: c.Kind, Unread: c.UnreadCount,
		Archived: c.Archived, ReadOnly: c.ReadOnly, Request: c.Request, LastActivity: agentTime(c.LastActivityAt),
		Muted: c.MutedUntil < 0 || c.MutedUntil > time.Now().UnixMilli(),
	}
	if m := c.LastMessage; m != nil {
		out.LastMessage = clip(m.Text, 160)
		if m.IsMe {
			out.LastMessage = "me: " + out.LastMessage
		} else if c.Kind != "dm" && m.SenderName != "" {
			out.LastMessage = m.SenderName + ": " + out.LastMessage
		}
	}
	return out
}

func toAgentMessage(m *model.Message) agentMessage {
	out := agentMessage{
		ID: m.ID, Time: agentTime(m.Timestamp), From: m.Sender.Name, Text: m.Text,
		Edited: m.EditedAt > 0, Deleted: m.Deleted,
	}
	if m.Sender.IsMe {
		out.From = "me"
		if m.Status == "failed" || m.Status == "pending" {
			out.Status = m.Status
		}
	}
	if m.Kind != "text" && m.Kind != "media" {
		out.Kind = m.Kind
	}
	if m.Poll != nil {
		out.Text = m.Poll.Question
		for _, o := range m.Poll.Options {
			out.Text += "\n- " + o.Text
		}
	}
	if m.ReplyTo != nil {
		out.ReplyTo = clip(m.ReplyTo.Text, 120)
	}
	for _, a := range m.Attachments {
		out.Files = append(out.Files, agentFile{ID: a.ID, Kind: a.Kind, Name: a.Name, Size: a.Size})
	}
	var reactions []string
	for _, r := range m.Reactions {
		reactions = append(reactions, r.Key+" "+strings.Join(r.Senders, ", "))
	}
	out.Reactions = strings.Join(reactions, "; ")
	return out
}

func clip(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return text
}

func (s *Server) agentListChats(_ http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	limit := queryInt(r, "limit")
	if limit <= 0 || limit > 200 {
		limit = 30
	}
	var chats []*model.Chat
	var next string
	var err error
	if text := q.Get("q"); text != "" {
		chats, err = s.Store.SearchChats(r.Context(), text, limit)
	} else {
		filter := q.Get("filter")
		if filter == "" {
			filter = "inbox"
		}
		chats, next, err = s.Store.ListChats(r.Context(), store.ChatFilter{Filter: filter, Network: q.Get("network"), Limit: limit, Cursor: q.Get("cursor")})
	}
	if err != nil {
		return nil, err
	}
	list := make([]agentChat, 0, len(chats))
	for _, c := range chats {
		list = append(list, toAgentChat(c))
	}
	out := map[string]any{"chats": list}
	if next != "" {
		out["next_cursor"] = next
	}
	return out, nil
}

func (s *Server) agentReadChat(_ http.ResponseWriter, r *http.Request) (any, error) {
	chat, err := s.chat(r)
	if err != nil {
		return nil, err
	}
	before, err := agentMoment(r.URL.Query().Get("before"))
	if err != nil {
		return nil, err
	}
	limit := queryInt(r, "limit")
	if limit <= 0 {
		limit = 30
	}
	msgs, more, err := s.Store.ListMessages(r.Context(), []string{chat.ID}, before, limit)
	if err != nil {
		return nil, err
	}
	list := make([]agentMessage, 0, len(msgs))
	oldest := int64(0)
	for _, m := range msgs {
		list = append(list, toAgentMessage(m))
		if oldest == 0 || m.Timestamp < oldest {
			oldest = m.Timestamp
		}
	}
	out := map[string]any{"chat": toAgentChat(chat), "messages": list}
	if more {
		out["older_before"] = strconv.FormatInt(oldest, 10)
	}
	return out, nil
}

// agentMoment reads milliseconds, a day or a full time. Empty is 0.
func agentMoment(text string) (int64, error) {
	if text == "" {
		return 0, nil
	}
	if ms, err := strconv.ParseInt(text, 10, 64); err == nil && ms > 1e11 {
		return ms, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04", time.DateOnly} {
		if t, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return t.UnixMilli(), nil
		}
	}
	return 0, badRequest("Write a time as 2026-12-31 or 2026-12-31T18:00")
}

func (s *Server) agentSearch(_ http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	query := store.SearchQuery{Text: q.Get("q"), From: q.Get("from"), In: q.Get("in"), Has: q.Get("has"), Limit: queryInt(r, "limit")}
	if id := q.Get("chat_id"); id != "" {
		query.ChatIDs = []string{id}
	}
	var err error
	if query.Before, err = agentMoment(q.Get("before")); err != nil {
		return nil, err
	}
	if query.After, err = agentMoment(q.Get("after")); err != nil {
		return nil, err
	}
	if minutes := queryInt(r, "minutes"); minutes > 0 {
		query.After = time.Now().Add(-time.Duration(minutes) * time.Minute).UnixMilli()
	}
	msgs, err := s.Store.SearchMessages(r.Context(), query)
	if err != nil {
		return nil, err
	}
	incoming := q.Get("incoming") == "true"
	list := make([]agentMessage, 0, len(msgs))
	for _, m := range msgs {
		if incoming && m.Sender.IsMe || m.Kind == "system" || m.Kind == "notice" {
			continue
		}
		b := toAgentMessage(m)
		b.Chat, b.ChatID = m.ChatTitle, m.ChatID
		list = append(list, b)
	}
	return map[string]any{"messages": list}, nil
}

// agentPatchChat changes what only the user sees. Marking as read tells nobody else.
func (s *Server) agentPatchChat(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Read     bool    `json:"read"`
		Archived *bool   `json:"archived"`
		RemindAt *string `json:"remind_at"`
	}
	if err := decode(w, r, &in); err != nil {
		return nil, err
	}
	chat, err := s.chat(r)
	if err != nil {
		return nil, err
	}
	patch := store.ChatPatch{Archived: in.Archived}
	if in.RemindAt != nil {
		at, err := agentMoment(*in.RemindAt)
		if err != nil {
			return nil, err
		}
		if at != 0 && at <= time.Now().UnixMilli() {
			return nil, badRequest("That time is over")
		}
		patch.SnoozedUntil = &at
	}
	if in.Read {
		if chat, err = s.Store.MarkChatRead(r.Context(), chat.ID); err != nil {
			return nil, err
		}
	}
	if patch.Archived != nil || patch.SnoozedUntil != nil {
		chat, err = s.Store.PatchChat(r.Context(), chat.ID, patch)
	}
	return briefChat(chat, err)
}

// agentWrite does something others can see: at once, or after the person said yes in Atrium.
func (s *Server) agentWrite(w http.ResponseWriter, r *http.Request) (any, error) {
	var in agent.Message
	if err := decode(w, r, &in); err != nil {
		return nil, err
	}
	m, err := s.prepareWrite(r, in)
	if err != nil {
		return nil, err
	}
	cleanup := func() {
		if m.Stored != "" {
			_ = os.Remove(m.Stored)
		}
	}
	if s.Agent.ChatsAllow(agent.ChatsSend) {
		defer cleanup()
		if !s.agentPace.allow(time.Now()) {
			return nil, &apiError{http.StatusTooManyRequests, "too_many", "That is a lot of messages at once. Wait a minute"}
		}
		done, err := s.doWrite(r, m)
		if err != nil {
			return nil, err
		}
		return map[string]any{"status": agent.StatusDone, "result": done}, nil
	}
	req, err := s.agentRequests.Add(agent.Request{Action: agent.ActionMessage, Message: m, Cleanup: cleanup})
	if err != nil {
		cleanup()
		if errors.Is(err, agent.ErrTooMany) {
			return nil, badRequest(sentence(err.Error()))
		}
		return nil, err
	}
	ctx, cancel := context.WithTimeout(r.Context(), agentWait)
	defer cancel()
	return agentResult(s.agentRequests.Wait(ctx, req.ID))
}

// confirmMessage does what the person said yes to.
func (s *Server) confirmMessage(r *http.Request, id string) (agent.Request, error) {
	req, err := s.agentRequests.Take(id)
	if err != nil {
		return req, err
	}
	_, err = s.doWrite(r, req.Message)
	return s.agentRequests.Finish(id, err)
}

// prepareWrite checks everything before the person is asked, and fills in what they need to see.
func (s *Server) prepareWrite(r *http.Request, in agent.Message) (*agent.Message, error) {
	ctx := r.Context()
	// Only what was asked for: names and quotes come from Atrium, not from the agent.
	m := &agent.Message{Kind: in.Kind, ChatID: in.ChatID, MessageID: in.MessageID}
	if in.Kind == agent.KindChat {
		acc, err := s.Store.GetAccount(ctx, in.AccountID)
		if err != nil {
			return nil, err
		}
		if in.PersonID == "" {
			return nil, badRequest("person_id is missing. Use find_person first")
		}
		m.AccountID, m.PersonID, m.ChatTitle = acc.ID, in.PersonID, in.PersonID
		return m, nil
	}

	var msg *model.Message
	var err error
	if m.MessageID != "" {
		if msg, err = s.Store.GetMessage(ctx, m.MessageID); err != nil {
			return nil, err
		}
		m.Quote = clip(msg.Text, 200)
		if m.ChatID == "" {
			m.ChatID = msg.ChatID
		}
	} else if in.Kind != agent.KindSend && in.Kind != agent.KindFile {
		return nil, badRequest("message_id is missing")
	}
	chat, err := s.Store.GetChat(ctx, m.ChatID)
	if err != nil {
		return nil, err
	}
	m.ChatTitle = chat.Title
	if msg != nil && msg.ChatID != chat.ID && in.Kind != agent.KindForward {
		return nil, badRequest("That message is in another chat")
	}
	if chat.ReadOnly && in.Kind != agent.KindReact {
		return nil, badRequest("The user cannot write in this chat")
	}
	switch in.Kind {
	case agent.KindSend, agent.KindEdit:
		m.Text = in.Text
		if err = checkText(chat, m.Text); err != nil {
			return nil, err
		}
		if in.Kind == agent.KindEdit && (!msg.Sender.IsMe || msg.Deleted || !chat.Capabilities.Edit) {
			return nil, badRequest("This message cannot be edited")
		}
	case agent.KindFile:
		m.Text = in.Text
		if !chat.Capabilities.Attachments {
			return nil, badRequest("This network does not support attachments")
		}
		if m.Path, m.Stored, err = s.copyForAgent(in.Path, chat); err != nil {
			return nil, err
		}
	case agent.KindDelete:
		if !msg.Sender.IsMe || msg.Deleted || !chat.Capabilities.Delete {
			return nil, badRequest("This message cannot be deleted")
		}
	case agent.KindReact:
		m.Emoji, m.Remove = in.Emoji, in.Remove
		if in.Emoji == "" || len(in.Emoji) > 64 || msg.Deleted || !chat.Capabilities.React {
			return nil, badRequest("You cannot react to this message")
		}
	case agent.KindForward:
		if in.ChatID == "" {
			return nil, badRequest("chat_id is missing")
		}
	default:
		return nil, badRequest("Unknown kind of message")
	}
	return m, nil
}

// copyForAgent copies the file now, so what is sent is what was there when the person was asked.
func (s *Server) copyForAgent(path string, chat *model.Chat) (clean, stored string, err error) {
	clean = filepath.Clean(path)
	// Opening a network share would send the user's credentials to that computer.
	if !filepath.IsAbs(clean) || strings.HasPrefix(clean, `\\`) || strings.HasPrefix(clean, "//") {
		return "", "", badRequest("Give the full path of a file on this computer")
	}
	info, err := os.Stat(clean)
	if err != nil || !info.Mode().IsRegular() {
		return "", "", badRequest("There is no file at that path")
	}
	limit := s.Media.FileLimit(chat.Capabilities.MaxFileSize)
	if err = s.Media.CheckSize(info.Size(), limit); err != nil {
		return "", "", tooLarge(err, limit)
	}
	if err = s.Media.CheckRoom(info.Size()); err != nil {
		return "", "", tooLarge(err, limit)
	}
	from, err := os.Open(clean) // #nosec G304 -- the user lets this agent send files, and sees which
	if err != nil {
		return "", "", badRequest("Atrium cannot read that file")
	}
	defer func() { _ = from.Close() }()
	to, err := s.Media.TempFile()
	if err != nil {
		return "", "", err
	}
	_, err = io.Copy(s.Media.LimitWriter(to, limit), from)
	if err = errors.Join(err, to.Close()); err != nil {
		_ = os.Remove(to.Name())
		return "", "", badRequest("Atrium could not copy that file, or it is larger than " + media.Human(limit))
	}
	return clean, to.Name(), nil
}

func (s *Server) doWrite(r *http.Request, m *agent.Message) (any, error) {
	ctx := r.Context()
	if m.Kind == agent.KindChat {
		return briefChat(s.Backend.StartChat(ctx, m.AccountID, m.PersonID))
	}
	chat, err := s.Store.GetChat(ctx, m.ChatID)
	if err != nil {
		return nil, err
	}
	var msg *model.Message
	if m.MessageID != "" {
		if msg, err = s.Store.GetMessage(ctx, m.MessageID); err != nil {
			return nil, err
		}
	}
	brief := func(sent *model.Message, err error) (any, error) {
		if err != nil {
			return nil, err
		}
		return toAgentMessage(sent), nil
	}
	switch m.Kind {
	case agent.KindSend:
		return brief(s.Backend.SendText(ctx, chat, model.Outgoing{Text: m.Text, ReplyTo: m.MessageID}))
	case agent.KindFile:
		info, err := os.Stat(m.Stored)
		if err != nil {
			return nil, err
		}
		kind := mime.TypeByExtension(filepath.Ext(m.Path))
		if kind == "" {
			kind = "application/octet-stream"
		}
		up := model.Upload{Path: m.Stored, Name: model.CleanFileName(filepath.Base(m.Path)), Mime: kind, Size: info.Size()}
		return brief(s.Backend.SendMedia(ctx, chat, up, model.Outgoing{Text: m.Text, ReplyTo: m.MessageID}))
	case agent.KindEdit:
		err = s.Backend.Edit(ctx, chat, msg, m.Text)
	case agent.KindDelete:
		return nil, s.Backend.Delete(ctx, chat, msg)
	case agent.KindReact:
		if m.Remove {
			err = s.Backend.Unreact(ctx, chat, msg, m.Emoji)
		} else {
			err = s.Backend.React(ctx, chat, msg, m.Emoji)
		}
	case agent.KindForward:
		sent, err := s.forwardTo(r, msg, chat, "")
		if out, ok := sent.(*model.Message); ok {
			return brief(out, err)
		}
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return brief(s.Store.GetMessage(ctx, m.MessageID))
}
