package channeladmin

import (
	"cmp"
	"context"
	"slices"
)

// Service implements the channel management of the administrator.
type Service struct {
	api  ChannelAPIGateway
	core CoreGateway
}

// NewService creates a Service.
//
// Parameters:
//   - api: access to the registered channels.
//   - core: access to the published list.
//
// Returns the service.
func NewService(api ChannelAPIGateway, core CoreGateway) Service {
	return Service{
		api:  api,
		core: core,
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

// ReloadList makes Core regenerate its channel list with the latest changes.
//
// Parameters:
//   - ctx: request context.
//
// Returns nil, ErrListNotReloaded or ErrCoreUnavailable.
func (srv *Service) ReloadList(ctx context.Context) error {
	return srv.core.Reload(ctx)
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

// DeleteChannel marks a channel as deleted and closes the gap in the list
// positions.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns nil, ErrChannelNotFound, ErrRejectedByAPI or ErrAPIUnavailable. If it
// fails renumbering, the channel stays deleted.
func (srv *Service) DeleteChannel(ctx context.Context, id string) error {
	list, index, err := srv.locate(ctx, id)
	if err != nil {
		return err
	}

	deleted := list[index]
	deleted.Status = ChannelStatusDeleted

	if err := srv.api.Replace(ctx, &deleted); err != nil {
		return err
	}

	return srv.renumber(ctx, slices.Delete(list, index, index+1))
}

// MoveChannelUp swaps a channel with the previous one in the list.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns nil, ErrChannelNotFound, ErrRejectedByAPI or ErrAPIUnavailable.
func (srv *Service) MoveChannelUp(ctx context.Context, id string) error {
	return srv.move(ctx, id, -1)
}

// MoveChannelDown swaps a channel with the next one in the list.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns nil, ErrChannelNotFound, ErrRejectedByAPI or ErrAPIUnavailable.
func (srv *Service) MoveChannelDown(ctx context.Context, id string) error {
	return srv.move(ctx, id, 1)
}

// move swaps a channel with a neighbor and renumbers the list. At the end of the
// list there is no neighbor, so it only renumbers.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//   - offset: distance to the neighbor.
//
// Returns the errors of locate and renumber.
func (srv *Service) move(ctx context.Context, id string, offset int) error {
	list, index, err := srv.locate(ctx, id)
	if err != nil {
		return err
	}

	if neighbor := index + offset; neighbor >= 0 && neighbor < len(list) {
		list[index], list[neighbor] = list[neighbor], list[index]
	}

	return srv.renumber(ctx, list)
}

// locate finds a channel in the list.
//
// Parameters:
//   - ctx: request context.
//   - id: channel identifier.
//
// Returns the list, the index of the channel in it, and ErrChannelNotFound or
// ErrAPIUnavailable.
func (srv *Service) locate(ctx context.Context, id string) ([]Channel, int, error) {
	list, err := srv.ListChannels(ctx)
	if err != nil {
		return nil, 0, err
	}

	index := slices.IndexFunc(list, func(c Channel) bool { return c.ID == id })
	if index < 0 {
		return nil, 0, ErrChannelNotFound
	}

	return list, index, nil
}

// renumber gives the channels consecutive positions starting at 1, replacing in
// ascending order only the ones that change. It stops at the first failure;
// running it again completes the work.
//
// Parameters:
//   - ctx: request context.
//   - list: channels in the order to keep.
//
// Returns nil or the error of the failed replacement.
func (srv *Service) renumber(ctx context.Context, list []Channel) error {
	for i, channel := range list {
		if channel.ListPosition == i+1 {
			continue
		}

		channel.ListPosition = i + 1

		if err := srv.api.Replace(ctx, &channel); err != nil {
			return err
		}
	}

	return nil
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
