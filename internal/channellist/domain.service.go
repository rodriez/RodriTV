package channellist

import (
	"cmp"
	"context"
	"slices"
)

// Service keeps the published channel list.
type Service struct {
	source   ChannelSourceGateway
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
// ones, ordered by list position. It must not run concurrently with
// ListChannels.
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

	srv.channels = list
	srv.loaded = true

	return nil
}

// ListChannels returns the published channels.
//
// Returns the list, or ErrListNotAvailable if it was never loaded.
func (srv *Service) ListChannels() ([]Channel, error) {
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
	for _, c := range srv.channels {
		if c.ID == id {
			return c, nil
		}
	}

	return Channel{}, ErrChannelNotFound
}
