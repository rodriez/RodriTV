package channellist

import "context"

//go:generate mockgen -source=api.gateways.go -destination=api.gateways_test.go -package=channellist_test

// ChannelListServiceGateway is the port the handler uses to get and reload the list.
type ChannelListServiceGateway interface {
	ListChannels() ([]Channel, error)
	// Load replaces the list. If it fails, the previous one is kept.
	Load(ctx context.Context) error
}
