package channellist

import "context"

//go:generate mockgen -source=domain.gateways.go -destination=domain.gateways_test.go -package=channellist_test

// ChannelSourceGateway is the port to read the registered channels.
type ChannelSourceGateway interface {
	ListChannels(ctx context.Context) ([]Channel, error)
}
