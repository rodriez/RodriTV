package tvchannels

import "context"

//go:generate mockgen -source=domain.gateways.go -destination=domain.gateways_test.go -package=tvchannels_test

// TvChannelStoreGateway defines the TV channel persistence contract
// that the infrastructure layer must implement.
type TvChannelStoreGateway interface {
	// Create persists a new channel.
	// It receives the context and the candidate channel to persist.
	// It returns an error if the operation fails.
	Create(ctx context.Context, candidate *TvChannel) error
	// GetByID looks up a channel by its ID.
	// It receives the context and the id of the channel to find.
	// It returns the found channel (empty if it does not exist) or an error.
	GetByID(ctx context.Context, id string) (TvChannel, error)
	// Replace replaces the data of an existing channel.
	// It receives the context and the channel with the new data.
	// It returns an error if the operation fails.
	Replace(ctx context.Context, candidate *TvChannel) error
	// Delete removes a channel by its ID.
	// It receives the context and the id of the channel to delete.
	// It returns an error if the operation fails.
	Delete(ctx context.Context, id string) error
	// List returns all stored channels.
	// It returns the list of channels or an error if the operation fails.
	List(ctx context.Context) ([]TvChannel, error)
}
