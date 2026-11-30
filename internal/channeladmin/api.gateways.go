package channeladmin

import "context"

//go:generate mockgen -source=api.gateways.go -destination=api.gateways_test.go -package=channeladmin_test

// ChannelServiceGateway is the port the handler consumes.
type ChannelServiceGateway interface {
	ListChannels(ctx context.Context) ([]Channel, error)
	ActivateChannel(ctx context.Context, id string) (Channel, error)
	PauseChannel(ctx context.Context, id string) (Channel, error)
}
