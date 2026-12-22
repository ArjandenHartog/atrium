package bridges

import (
	"context"
	"time"

	"github.com/IAMichan/atrium/core/internal/model"
)

const (
	wakeTick = 15 * time.Second
	// wakeGap is how late a tick must be before it counts as sleep, so a busy computer does not.
	wakeGap = time.Minute
	// wakeSettle gives the network card and Wi-Fi a moment to come back.
	wakeSettle = 5 * time.Second
)

// slept reports whether the computer was asleep between two ticks. Only the wall clock keeps
// running while it sleeps, on every system, so the monotonic part is left out.
func slept(last, now time.Time) bool { return now.Round(0).Sub(last.Round(0)) > wakeTick+wakeGap }

// watchSleep reconnects every account after the computer slept. The connections are dead then,
// but it can take the connectors minutes to notice, and new messages stay away that long.
func (m *Manager) watchSleep(ctx context.Context) {
	ticker := time.NewTicker(wakeTick)
	defer ticker.Stop()
	last := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		now := time.Now()
		if slept(last, now) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wakeSettle):
			}
			m.log.Info().Msg("The computer was asleep, reconnecting")
			m.ReconnectAll(ctx)
			now = time.Now()
		}
		last = now
	}
}

// ReconnectAll renews the connection of every account that is still signed in.
func (m *Manager) ReconnectAll(ctx context.Context) {
	accounts, err := m.store.ListAccounts(ctx)
	if err != nil {
		return
	}
	for _, a := range accounts {
		if a.State == model.StateBadCredentials || a.State == model.StateLoggedOut {
			continue
		}
		if err = m.Reconnect(ctx, a.ID); err != nil {
			m.log.Warn().Err(err).Str("network", a.Network).Msg("Could not reconnect")
		}
	}
}
