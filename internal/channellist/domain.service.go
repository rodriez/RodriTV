package channellist

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// Service keeps the published channel list in its store, which is the only
// place the list is read from.
type Service struct {
	source ChannelSourceGateway
	store  ChannelStoreGateway
	// loading lets one load run at a time, so an older read never replaces a
	// newer one.
	loading sync.Mutex
}

// NewService creates a Service.
//
// Parameters:
//   - source: where the channels are read from.
//   - store: where the published list is kept.
//
// Returns the Service.
func NewService(source ChannelSourceGateway, store ChannelStoreGateway) Service {
	return Service{
		source: source,
		store:  store,
	}
}

// Load reads the channels from the source and stores the list with the active
// ones, ordered by list position. A call made while another load is running
// waits for it to finish.
//
// Parameters:
//   - ctx: context of the load.
//
// Returns the source error if the channels cannot be read, or the store error
// if the list cannot be saved. In both cases the stored list is kept.
func (srv *Service) Load(ctx context.Context) error {
	srv.loading.Lock()
	defer srv.loading.Unlock()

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

	return srv.store.Save(list)
}

// LoadWithRetry loads the list, trying again if it fails. It stops at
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
// Returns the stored list, or ErrListNotAvailable if there is none.
func (srv *Service) ListChannels() ([]Channel, error) {
	return srv.store.Read()
}

// GetChannel looks up a published channel.
//
// Parameters:
//   - id: channel identifier.
//
// Returns the channel, or ErrChannelNotFound if it is not in the stored list or
// there is no list.
func (srv *Service) GetChannel(id string) (Channel, error) {
	list, err := srv.store.Read()
	if err != nil {
		return Channel{}, ErrChannelNotFound
	}

	for _, c := range list {
		if c.ID == id {
			return c, nil
		}
	}

	return Channel{}, ErrChannelNotFound
}
