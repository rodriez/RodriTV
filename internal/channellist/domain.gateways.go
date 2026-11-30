package channellist

import "context"

//go:generate mockgen -source=domain.gateways.go -destination=domain.gateways_test.go -package=channellist_test

// ChannelSourceGateway is the port to read the registered channels.
type ChannelSourceGateway interface {
	ListChannels(ctx context.Context) ([]Channel, error)
}

// ChannelStoreGateway is the port to keep the published list across restarts.
type ChannelStoreGateway interface {
	// Save replaces the stored list. If it fails, the previous one is kept.
	Save(channels []Channel) error
	// Read returns the stored list, or ErrListNotAvailable if there is none or
	// it cannot be read.
	Read() ([]Channel, error)
}
