package channeladmin

import "context"

//go:generate mockgen -source=domain.gateways.go -destination=domain.gateways_test.go -package=channeladmin_test

// CoreGateway is the port to RodriTV Core.
type CoreGateway interface {
	// Reload asks Core to regenerate its channel list. It returns
	// ErrListNotReloaded if Core kept the previous one, or ErrCoreUnavailable.
	Reload(ctx context.Context) error
}

// ChannelAPIGateway is the port to RodriTV API.
type ChannelAPIGateway interface {
	List(ctx context.Context) ([]Channel, error)
	// Get returns an empty Channel if it does not exist.
	Get(ctx context.Context, id string) (Channel, error)
	// Create registers a new channel. The API assigns its ID.
	Create(ctx context.Context, candidate *Channel) error
	// Replace overwrites every attribute of the channel.
	Replace(ctx context.Context, candidate *Channel) error
}
