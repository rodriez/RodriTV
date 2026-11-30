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
	existing, err := srv.api.Get(ctx, id)
	if err != nil {
		return Channel{}, err
	}

	if existing.Empty() || !existing.Managed() {
		return Channel{}, ErrChannelNotFound
	}

	existing.Status = status

	if err := srv.api.Replace(ctx, &existing); err != nil {
		return Channel{}, err
	}

	return existing, nil
}
