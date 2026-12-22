// Package schedule does the things that happen at a set time: messages that
// were scheduled or held back for undo, reminders, and snoozed chats that
// come back.
package schedule

import (
	"context"
	"errors"
	"time"

	"github.com/rs/zerolog"

	"github.com/IAMichan/atrium/core/internal/model"
	"github.com/IAMichan/atrium/core/internal/store"
)

// maxSleep bounds the wait, so a laptop that slept or a changed clock is
// noticed quickly.
const maxSleep = 15 * time.Second

// Sender sends a text message; the API backends implement it.
type Sender interface {
	SendText(ctx context.Context, chat *model.Chat, out model.Outgoing) (*model.Message, error)
}

type Scheduler struct {
	log   zerolog.Logger
	store *store.Store
	send  Sender
	wake  chan struct{}
	// Skip, when set, names messages that another device sends (see sync).
	Skip func(id string) bool
}

func New(log zerolog.Logger, st *store.Store, send Sender) *Scheduler {
	return &Scheduler{
		log: log.With().Str("component", "schedule").Logger(), store: st, send: send,
		wake: make(chan struct{}, 1),
	}
}

// Wake makes Run look at the list again, after it was changed.
func (s *Scheduler) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Run blocks until ctx ends.
func (s *Scheduler) Run(ctx context.Context) {
	for {
		s.tick(ctx)
		timer := time.NewTimer(s.untilNext(ctx))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (s *Scheduler) untilNext(ctx context.Context) time.Duration {
	list, err := s.store.ListScheduled(ctx)
	if err != nil {
		return maxSleep
	}
	wait := maxSleep
	for _, m := range list {
		if m.Error == "" && (s.Skip == nil || !s.Skip(m.ID)) {
			wait = min(wait, time.Until(time.UnixMilli(m.SendAt)))
			break
		}
	}
	if at := s.store.NextReminder(ctx); at > 0 {
		wait = min(wait, time.Until(time.UnixMilli(at)))
	}
	return max(250*time.Millisecond, wait)
}

func (s *Scheduler) tick(ctx context.Context) {
	if _, err := s.store.ExpireSnoozes(ctx); err != nil && ctx.Err() == nil {
		s.log.Warn().Err(err).Msg("Failed to expire snoozes")
	}
	if err := s.store.FireReminders(ctx); err != nil && ctx.Err() == nil {
		s.log.Warn().Err(err).Msg("Failed to show reminders")
	}
	due, err := s.store.DueScheduled(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn().Err(err).Msg("Failed to read scheduled messages")
		}
		return
	}
	for _, m := range due {
		if s.Skip != nil && s.Skip(m.ID) {
			continue
		}
		if _, err = s.SendNow(ctx, m); errors.Is(err, store.ErrBusy) {
			continue
		} else if err != nil && ctx.Err() == nil {
			s.log.Warn().Err(err).Msg("Scheduled message was not sent")
			_ = s.store.FailScheduled(ctx, m.ID, err.Error())
		}
	}
}

// SendNow sends a scheduled message right away. It is marked as sending first and
// removed when the network took it, so it is sent at most once by itself. If the
// program ends in between it is not lost: it stays on the list as interrupted, and
// the person chooses to send it again or discard it.
func (s *Scheduler) SendNow(ctx context.Context, m *model.Scheduled) (*model.Message, error) {
	chat, err := s.store.GetChat(ctx, m.ChatID)
	if err != nil {
		return nil, err
	}
	if err = s.store.BeginSending(ctx, m.ID); err != nil {
		return nil, err
	}
	msg, err := s.send.SendText(ctx, chat, model.Outgoing{
		Text: m.Text, ReplyTo: m.ReplyTo, ThreadRoot: m.ThreadRoot, Mentions: m.Mentions, TxnID: m.ID,
	})
	if err != nil {
		_ = s.store.FailScheduled(ctx, m.ID, err.Error())
		return msg, err
	}
	if rerr := s.store.RemoveScheduled(ctx, m.ID); rerr != nil && !errors.Is(rerr, store.ErrNotFound) {
		s.log.Warn().Err(rerr).Msg("A sent scheduled message could not be taken off the list")
	}
	return msg, nil
}
