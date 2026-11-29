package tvchannels

import "context"

//go:generate mockgen -source=api.gateways.go -destination=api.gateways_test.go -package=tvchannels_test

// TvChannelServiceGateway defines the TV channel service layer contract
// consumed by the HTTP handlers.
type TvChannelServiceGateway interface {
	// AddChannel creates a new TV channel.
	// It receives the context and the channel to create.
	// It returns the created channel or an error.
	AddChannel(ctx context.Context, tvChannel TvChannel) (TvChannel, error)
	// GetChannel looks up a channel by its ID.
	// It receives the context and the id of the channel to find.
	// It returns the found channel or an error if it does not exist.
	GetChannel(ctx context.Context, id string) (TvChannel, error)
	// ReplaceChannel replaces the data of an existing channel.
	// It receives the context and the candidate channel with the new data.
	// It returns the updated channel or an error.
	ReplaceChannel(ctx context.Context, candidate TvChannel) (TvChannel, error)
	// DeleteChannel removes a channel by its ID.
	// It receives the context and the id of the channel to delete.
	// It returns the deleted channel or an error.
	DeleteChannel(ctx context.Context, id string) (TvChannel, error)
	// ListChannels returns all stored channels.
	// It returns the list of channels or an error.
	ListChannels(ctx context.Context) ([]TvChannel, error)
}
