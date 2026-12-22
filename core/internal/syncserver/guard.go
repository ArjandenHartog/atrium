package syncserver

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/netip"
	"time"
)

// How the server slows down guessing without letting a stranger lock someone out.
//
//   - Failures count per account name AND address, so a stranger who hammers a
//     name only locks themselves.
//   - An address the account has signed in from before ("known") gets a much
//     larger allowance and is not held up by the name-wide counter.
//   - The name-wide counter is high on purpose: it only trips when many
//     different addresses guess at the same account, and then only new
//     addresses are held up, for at most a few minutes at a time.
const (
	freeNew     = 5   // wrong tries from an unknown address before it waits
	freeKnown   = 20  // the same for an address the account used before
	freeName    = 100 // wrong tries from everywhere before unknown addresses wait
	freeInvite  = 5   // wrong invite codes per address
	freeTaken   = 10  // "name taken" answers per address
	failWindow  = time.Hour
	knownMaxAge = 90 * 24 * time.Hour
)

// addrKey is the address of the caller as a short hash, an IPv6 address
// reduced to its /64. The server does not keep addresses in the clear.
func (s *Server) addrKey(r *http.Request) string {
	ip := s.clientIP(r)
	if a, err := netip.ParseAddr(ip); err == nil {
		a = a.WithZone("").Unmap()
		if a.Is6() {
			if p, err := a.Prefix(64); err == nil {
				ip = p.String()
			}
		}
	}
	return hex.EncodeToString(s.hash([]byte("addr|" + ip))[:12])
}

func (s *Server) knownAddr(ctx context.Context, userID, addr string) bool {
	if userID == "" {
		return false
	}
	var seen int64
	err := s.db.QueryRowContext(ctx, `SELECT seen FROM known_addr WHERE user_id = ? AND addr = ?`, userID, addr).Scan(&seen)
	return err == nil && s.now().UnixMilli()-seen < knownMaxAge.Milliseconds()
}

func (s *Server) rememberAddr(ctx context.Context, userID, addr string) {
	_, _ = s.db.ExecContext(ctx, `
		INSERT INTO known_addr (user_id, addr, seen) VALUES (?, ?, ?)
		ON CONFLICT (user_id, addr) DO UPDATE SET seen = excluded.seen`, userID, addr, s.now().UnixMilli())
}

// attempt starts one try of a secret (password, recovery key) for a name.
// userID is "" when the name does not exist.
type attempt struct {
	s       *Server
	pair    string
	free    int
	nameKey string
	known   bool
	Refused bool
}

func (s *Server) attempt(r *http.Request, kind, name, userID string) *attempt {
	addr := s.addrKey(r)
	a := &attempt{s: s, nameKey: kind + "|" + name}
	a.known = s.knownAddr(r.Context(), userID, addr)
	a.pair, a.free = kind+"|"+name+"|"+addr, freeNew
	if a.known {
		a.pair, a.free = kind+"k|"+name+"|"+addr, freeKnown
	}
	a.Refused = s.throttle(a.pair) || (!a.known && s.throttle(a.nameKey))
	return a
}

func (a *attempt) Fail() {
	a.s.failedN(a.pair, a.free)
	if !a.known {
		a.s.failedN(a.nameKey, freeName)
	}
}

func (a *attempt) Succeed() { a.s.succeeded(a.pair) }
