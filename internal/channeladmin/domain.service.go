package channeladmin

import (
	"cmp"
	"context"
	"slices"
)

// Service implements the channel management of the administrator.
type Service struct {
	api ChannelAPIGateway
}

// NewService creates a Service.
//
// Parameters:
//   - api: access to the registered channels.
//
// Returns the service.
func NewService(api ChannelAPIGateway) Service {
	return Service{
		api: api,
	}
}

// ListChannels returns the active and paused channels ordered by list position.
//
// Parameters:
//   - ctx: request context.
//
// Returns the channels, or ErrAPIUnavailable.
func (srv *Service) ListChannels(ctx context.Context) ([]Channel, error) {
	all, err := srv.api.List(ctx)
	if err != nil {
		return nil, err
	}

	list := slices.DeleteFunc(all, func(c Channel) bool { return !c.Managed() })
	slices.SortStableFunc(list, func(a, b Channel) int { return cmp.Compare(a.ListPosition, b.ListPosition) })

	return list, nil
}

// ActivateChannel sets a channel as active.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns the updated channel, ErrChannelNotFound or ErrAPIUnavailable.
func (srv *Service) ActivateChannel(ctx context.Context, id string) (Channel, error) {
	return srv.changeStatus(ctx, id, ChannelStatusActive)
}

// PauseChannel sets a channel as paused.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns the updated channel, ErrChannelNotFound or ErrAPIUnavailable.
func (srv *Service) PauseChannel(ctx context.Context, id string) (Channel, error) {
	return srv.changeStatus(ctx, id, ChannelStatusPaused)
}

// changeStatus replaces a channel changing only its status. A deleted channel
// cannot be recovered.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//   - status: new status.
//
// Returns the updated channel, ErrChannelNotFound or ErrAPIUnavailable.
func (srv *Service) changeStatus(ctx context.Context, id string, status ChannelStatus) (Channel, error) {
	existing, err := srv.GetChannel(ctx, id)
	if err != nil {
		return Channel{}, err
	}

	existing.Status = status

	if err := srv.api.Replace(ctx, &existing); err != nil {
		return Channel{}, err
	}

	return existing, nil
}

// NewChannelDraft prepares the data to start a new channel: the next free list
// position and a first signal.
//
// Parameters:
//   - ctx: request context.
//
// Returns the draft, or ErrAPIUnavailable.
func (srv *Service) NewChannelDraft(ctx context.Context) (Channel, error) {
	list, err := srv.ListChannels(ctx)
	if err != nil {
		return Channel{}, err
	}

	position := 1
	if len(list) > 0 {
		position = list[len(list)-1].ListPosition + 1
	}

	return Channel{
		ListPosition: position,
		Status:       ChannelStatusPaused,
		Signals:      []Signal{{Priority: 1}},
	}, nil
}

// GetChannel looks up a channel the administrator can change.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns the channel, ErrChannelNotFound or ErrAPIUnavailable.
func (srv *Service) GetChannel(ctx context.Context, id string) (Channel, error) {
	existing, err := srv.api.Get(ctx, id)
	if err != nil {
		return Channel{}, err
	}

	if existing.Empty() || !existing.Managed() {
		return Channel{}, ErrChannelNotFound
	}

	return existing, nil
}

// CreateChannel registers a new channel, always paused.
//
// Parameters:
//   - ctx: request context.
//   - candidate: data of the channel.
//
// Returns nil, a validation error or ErrAPIUnavailable.
func (srv *Service) CreateChannel(ctx context.Context, candidate Channel) error {
	candidate.ID = ""
	candidate.Status = ChannelStatusPaused

	if err := srv.validate(ctx, &candidate); err != nil {
		return err
	}

	return srv.api.Create(ctx, &candidate)
}

// UpdateChannel overwrites an existing channel.
//
// Parameters:
//   - ctx: request context.
//   - candidate: new data, with the ID of the channel.
//
// Returns nil, a validation error, ErrChannelNotFound or ErrAPIUnavailable.
func (srv *Service) UpdateChannel(ctx context.Context, candidate Channel) error {
	if _, err := srv.GetChannel(ctx, candidate.ID); err != nil {
		return err
	}

	if err := srv.validate(ctx, &candidate); err != nil {
		return err
	}

	return srv.api.Replace(ctx, &candidate)
}

// validate checks a channel against the registered ones.
//
// Parameters:
//   - ctx: request context.
//   - candidate: channel to check.
//
// Returns nil, a validation error or ErrAPIUnavailable.
func (srv *Service) validate(ctx context.Context, candidate *Channel) error {
	registered, err := srv.api.List(ctx)
	if err != nil {
		return err
	}

	return candidate.Validate(registered)
}
