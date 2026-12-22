package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

// What an agent can ask for. The person answers in the app.
const (
	ActionAdd    = "add"
	ActionRemove = "remove"
	ActionMove   = "move" // several accounts at once, from another app
	// ActionMessage is something that others get to see, such as a message. After a yes the core does it.
	ActionMessage = "message"
)

// The states of a Request.
const (
	StatusWaiting  = "waiting"  // the person has not answered yet
	StatusAccepted = "accepted" // the person is signing in
	StatusDone     = "done"
	StatusDeclined = "declined"
	StatusExpired  = "expired"
	StatusFailed   = "failed" // the person said yes, but it did not work: see Error
)

const (
	requestTTL  = 15 * time.Minute
	keepFor     = time.Hour
	maxRequests = 10
	// MaxMove is how many accounts one request can move.
	MaxMove = 50
)

var (
	ErrTooMany   = errors.New("there are too many open requests; the user has to answer those in Atrium first")
	ErrNoRequest = errors.New("no such request")
	ErrFinished  = errors.New("this request is already finished")
)

// Request is one thing an agent asked for.
type Request struct {
	ID        string `json:"id"`
	Action    string `json:"action"`
	Network   string `json:"network"`
	FlowID    string `json:"flow_id,omitempty"`
	AccountID string `json:"account_id,omitempty"`
	// Source is the app to read the accounts from ("beeper"), Accounts the ones the agent names.
	Source    string        `json:"source,omitempty"`
	Accounts  []MoveAccount `json:"accounts,omitempty"`
	Message   *Message      `json:"message,omitempty"`
	Status    string        `json:"status"`
	Error     string        `json:"error,omitempty"`
	CreatedAt int64         `json:"created_at"`

	// Cleanup runs once when the request is finished, whatever the answer was.
	Cleanup func() `json:"-"`
}

// The kinds of a Message.
const (
	KindSend    = "send"
	KindFile    = "file"
	KindEdit    = "edit"
	KindDelete  = "delete"
	KindReact   = "react"
	KindForward = "forward"
	KindChat    = "chat" // start a chat with someone
)

// Message is one thing to do in a chat. What the person sees is what is done.
type Message struct {
	Kind      string `json:"kind"`
	ChatID    string `json:"chat_id,omitempty"`
	ChatTitle string `json:"chat_title,omitempty"`
	Text      string `json:"text,omitempty"`
	// MessageID is the message this is about: to reply to, change, react to or forward. Quote is its text.
	MessageID string `json:"message_id,omitempty"`
	Quote     string `json:"quote,omitempty"`
	Emoji     string `json:"emoji,omitempty"`
	Remove    bool   `json:"remove,omitempty"` // the reaction
	// Path is the file to send; Stored is the copy that was made of it when the agent asked.
	Path   string `json:"path,omitempty"`
	Stored string `json:"-"`
	// AccountID and PersonID are for starting a chat.
	AccountID string `json:"account_id,omitempty"`
	PersonID  string `json:"person_id,omitempty"`
}

// MoveAccount is one account to connect. Label says whose it is, for the person.
type MoveAccount struct {
	Network string `json:"network"`
	Label   string `json:"label,omitempty"`
}

func (r Request) open() bool { return r.Status == StatusWaiting || r.Status == StatusAccepted }

type entry struct {
	Request
	changed chan struct{} // closed and replaced on every change
	timer   *time.Timer
}

// Requests holds the open requests in memory. A restart of the core forgets them.
type Requests struct {
	publish func(Request)

	mu   sync.Mutex
	list []*entry
}

// NewRequests calls publish on every change.
func NewRequests(publish func(Request)) *Requests { return &Requests{publish: publish} }

// Add registers a request. Asking twice for the same thing gives the request that is still open.
func (q *Requests) Add(r Request) (Request, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	open := 0
	for _, e := range q.list {
		if !e.open() {
			continue
		}
		if r.Action != ActionMessage && e.Action == r.Action && e.Network == r.Network && (r.Action == ActionAdd || e.AccountID == r.AccountID) {
			return e.Request, nil
		}
		open++
	}
	if open >= maxRequests {
		return Request{}, ErrTooMany
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return Request{}, err
	}
	r.ID, r.Status, r.CreatedAt = hex.EncodeToString(b), StatusWaiting, time.Now().UnixMilli()
	e := &entry{Request: r, changed: make(chan struct{})}
	e.timer = time.AfterFunc(requestTTL, func() { _, _ = q.Set(r.ID, StatusExpired, "") })
	q.list = append(q.list, e)
	q.publish(r)
	return r, nil
}

// Open lists what still needs the person, oldest first.
func (q *Requests) Open() []Request {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := []Request{}
	for _, e := range q.list {
		if e.open() {
			out = append(out, e.Request)
		}
	}
	return out
}

func (q *Requests) find(id string) *entry {
	for _, e := range q.list {
		if e.ID == id {
			return e
		}
	}
	return nil
}

// Take accepts a message request. Only one caller gets it, so it is done once.
func (q *Requests) Take(id string) (Request, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if e := q.find(id); e != nil && e.Status != StatusWaiting {
		return e.Request, ErrFinished
	}
	return q.set(id, StatusAccepted, "", "")
}

// Finish tells how a message request that was taken ended.
func (q *Requests) Finish(id string, err error) (Request, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err != nil {
		return q.set(id, StatusFailed, "", err.Error())
	}
	return q.set(id, StatusDone, "", "")
}

// Get finds a request.
func (q *Requests) Get(id string) (Request, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if e := q.find(id); e != nil {
		return e.Request, nil
	}
	return Request{}, ErrNoRequest
}

// Set changes the status. accountID is the account that was added, if any.
func (q *Requests) Set(id, status, accountID string) (Request, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.set(id, status, accountID, "")
}

func (q *Requests) set(id, status, accountID, failure string) (Request, error) {
	e := q.find(id)
	if e == nil {
		return Request{}, ErrNoRequest
	}
	if !e.open() {
		return e.Request, ErrFinished
	}
	e.Status, e.Error = status, failure
	if accountID != "" {
		e.AccountID = accountID
	}
	if status == StatusAccepted {
		e.timer.Stop() // the person is busy with it, however long that takes
	}
	close(e.changed)
	e.changed = make(chan struct{})
	if !e.open() {
		e.timer.Stop()
		if e.Cleanup != nil {
			e.Cleanup()
		}
		time.AfterFunc(keepFor, func() { q.forget(id) })
	}
	q.publish(e.Request)
	return e.Request, nil
}

// DeclineAll closes everything that is open, for when access is turned off.
func (q *Requests) DeclineAll() { q.decline(func(Request) bool { return true }) }

// DeclineMessages closes what agents still wanted to say.
func (q *Requests) DeclineMessages() {
	q.decline(func(r Request) bool { return r.Action == ActionMessage })
}

func (q *Requests) decline(which func(Request) bool) {
	for _, r := range q.Open() {
		// What is being sent right now cannot be stopped any more.
		if !which(r) || r.Action == ActionMessage && r.Status == StatusAccepted {
			continue
		}
		_, _ = q.Set(r.ID, StatusDeclined, "")
	}
}

func (q *Requests) forget(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, e := range q.list {
		if e.ID == id {
			q.list = append(q.list[:i], q.list[i+1:]...)
			return
		}
	}
}

// Wait returns the request when it is finished, or as it is when ctx ends.
func (q *Requests) Wait(ctx context.Context, id string) (Request, error) {
	for {
		q.mu.Lock()
		e := q.find(id)
		if e == nil {
			q.mu.Unlock()
			return Request{}, ErrNoRequest
		}
		r, changed := e.Request, e.changed
		q.mu.Unlock()
		if !r.open() {
			return r, nil
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return r, nil
		}
	}
}
