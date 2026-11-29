package tvchannels

import (
	"context"
	"log/slog"
	"time"
	"uuid"
)

// Service implements the TV channel business logic
// using a TvChannelStoreGateway as the persistence layer.
type Service struct {
	store TvChannelStoreGateway
}

// NewService creates a new Service instance.
// It receives the store, the TvChannelStoreGateway implementation to use.
// It returns the initialized Service.
func NewService(store TvChannelStoreGateway) Service {
	return Service{
		store: store,
	}
}

// AddChannel creates a new TV channel assigning it an ID, PAUSED status
// and timestamps, then validates and persists it.
// It receives the context and the candidate channel with the data to create.
// It returns the created channel or a validation error; it returns ErrInternal
// if persistence fails.
func (srv *Service) AddChannel(ctx context.Context, candidate TvChannel) (TvChannel, error) {
	candidate.ID = uuid.NewV4().String()
	candidate.Status = TVChannelStatusPaused
	candidate.CreatedAt = time.Now()
	candidate.UpdatedAt = time.Now()

	if err := candidate.Validate(); err != nil {
		return TvChannel{}, err
	}

	if err := srv.store.Create(ctx, &candidate); err != nil {
		slog.Error("error ocurred trying to create channel", "error", err)
		return TvChannel{}, ErrInternal
	}

	return candidate, nil
}

// GetChannel looks up a TV channel by its ID.
// It receives the context and the id of the channel to find.
// It returns the found channel; it returns ErrInvalidID if the id is empty
// or the channel does not exist, and ErrInternal if persistence fails.
func (srv *Service) GetChannel(ctx context.Context, id string) (TvChannel, error) {
	if id == "" {
		return TvChannel{}, ErrInvalidID
	}

	tvchannel, err := srv.store.GetByID(ctx, id)

	if err != nil {
		slog.Error("error ocurred trying to get channel", "error", err)
		return TvChannel{}, ErrInternal
	}

	if tvchannel.Empty() {
		return TvChannel{}, ErrInvalidID
	}

	return tvchannel, nil
}

// ReplaceChannel replaces the data of an existing channel keeping
// its creation date and updating the modification date.
// It receives the context and the candidate channel with the new data (must include the ID).
// It returns the updated channel or a validation error; it returns ErrInvalidID
// if the channel does not exist and ErrInternal if persistence fails.
func (srv *Service) ReplaceChannel(ctx context.Context, candidate TvChannel) (TvChannel, error) {
	existing, err := srv.GetChannel(ctx, candidate.ID)
	if err != nil {
		return TvChannel{}, err
	}

	candidate.UpdatedAt = time.Now()
	candidate.CreatedAt = existing.CreatedAt

	if err := candidate.Validate(); err != nil {
		return TvChannel{}, err
	}

	if err := srv.store.Replace(ctx, &candidate); err != nil {
		slog.Error("error ocurred trying to replace channel", "error", err)
		return TvChannel{}, ErrInternal
	}

	return candidate, nil
}

// DeleteChannel removes a TV channel by its ID.
// It receives the context and the id of the channel to delete.
// It returns the deleted channel; it returns ErrInvalidID if the channel
// does not exist and ErrInternal if persistence fails.
func (srv *Service) DeleteChannel(ctx context.Context, id string) (TvChannel, error) {
	existing, err := srv.GetChannel(ctx, id)
	if err != nil {
		return TvChannel{}, err
	}

	if err := srv.store.Delete(ctx, id); err != nil {
		slog.Error("error ocurred trying to delete channel", "error", err)
		return TvChannel{}, ErrInternal
	}

	return existing, nil
}

// ListChannels returns all stored TV channels.
// It returns the list of channels or ErrInternal if persistence fails.
func (srv *Service) ListChannels(ctx context.Context) ([]TvChannel, error) {
	list, err := srv.store.List(ctx)

	if err != nil {
		slog.Error("error ocurred trying to get channel", "error", err)
		return nil, ErrInternal
	}

	return list, nil
}
