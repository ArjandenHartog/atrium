package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

// A WebSocket request cannot carry an Authorization header, so the stream is opened
// with a ticket: a random value that works once, for 30 seconds, and is fetched with
// the real token (POST /v1/stream/ticket). A URL that ends up in a log or a crash
// report holds nothing that is still valid a minute later, and never the API token.
const (
	ticketTTL  = 30 * time.Second
	maxTickets = 32
)

type ticketBox struct {
	mu sync.Mutex
	m  map[string]time.Time
}

func (b *ticketBox) issue(now time.Time) (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = map[string]time.Time{}
	}
	for t, exp := range b.m {
		if now.After(exp) {
			delete(b.m, t)
		}
	}
	if len(b.m) >= maxTickets {
		return "", false
	}
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	t := hex.EncodeToString(raw)
	b.m[t] = now.Add(ticketTTL)
	return t, true
}

// take uses a ticket up. It is compared against every live one in constant time per entry.
func (b *ticketBox) take(got string, now time.Time) bool {
	if len(got) != 48 {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	ok := false
	for t, exp := range b.m {
		if subtle.ConstantTimeCompare([]byte(t), []byte(got)) == 1 {
			delete(b.m, t)
			ok = !now.After(exp)
		}
	}
	return ok
}

func (s *Server) streamTicket(_ http.ResponseWriter, _ *http.Request) (any, error) {
	t, ok := s.tickets.issue(time.Now())
	if !ok {
		return nil, &apiError{http.StatusTooManyRequests, "rate_limited", "Too many stream tickets are waiting"}
	}
	return map[string]any{"ticket": t, "expires_in": int(ticketTTL / time.Second)}, nil
}
