package channellist

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// Service keeps the published channel list. It is safe to load the list while
// it is being queried.
type Service struct {
	source   ChannelSourceGateway
	mu       sync.RWMutex
	channels []Channel
	loaded   bool
}

// NewService creates a Service.
//
// Parameters:
//   - source: where the channels are read from.
//
// Returns a Service without a loaded list.
func NewService(source ChannelSourceGateway) Service {
	return Service{
		source: source,
	}
}

// Load reads the channels from the source and builds the list with the active
// ones, ordered by list position.
//
// Parameters:
//   - ctx: context of the load.
//
// Returns the source error if the channels cannot be read, leaving the current
// list untouched.
func (srv *Service) Load(ctx context.Context) error {
	registered, err := srv.source.ListChannels(ctx)
	if err != nil {
		return err
	}

	list := []Channel{}
	for _, c := range registered {
		if c.Active() {
			list = append(list, c)
		}
	}

	slices.SortStableFunc(list, func(a, b Channel) int {
		return cmp.Compare(a.ListPosition, b.ListPosition)
	})

	srv.mu.Lock()
	defer srv.mu.Unlock()

	srv.channels = list
	srv.loaded = true

	return nil
}

// LoadWithRetry loads the list, trying again if the source fails. It stops at
// the first success.
//
// Parameters:
//   - ctx: cancels the waits and the remaining attempts.
//   - attempts: total number of attempts.
//   - delay: wait between attempts.
//
// Returns the error of the last attempt, or ctx.Err() if canceled while waiting.
func (srv *Service) LoadWithRetry(ctx context.Context, attempts int, delay time.Duration) error {
	for attempt := 1; ; attempt++ {
		err := srv.Load(ctx)
		if err == nil || attempt >= attempts {
			return err
		}
		slog.Warn("channel list not loaded, will try again", "attempt", attempt, "attempts", attempts, "delay", delay, "error", err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}

// ListChannels returns the published channels.
//
// Returns the list, or ErrListNotAvailable if it was never loaded.
func (srv *Service) ListChannels() ([]Channel, error) {
	srv.mu.RLock()
	defer srv.mu.RUnlock()

	if !srv.loaded {
		return nil, ErrListNotAvailable
	}

	return srv.channels, nil
}

// GetChannel looks up a published channel.
//
// Parameters:
//   - id: channel identifier.
//
// Returns the channel, or ErrChannelNotFound if it is not in the list.
func (srv *Service) GetChannel(id string) (Channel, error) {
	srv.mu.RLock()
	defer srv.mu.RUnlock()

	for _, c := range srv.channels {
		if c.ID == id {
			return c, nil
		}
	}

	return Channel{}, ErrChannelNotFound
}
