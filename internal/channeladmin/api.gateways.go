package channeladmin

import "context"

//go:generate mockgen -source=api.gateways.go -destination=api.gateways_test.go -package=channeladmin_test

// ChannelServiceGateway is the port the handler consumes.
type ChannelServiceGateway interface {
	ListChannels(ctx context.Context) ([]Channel, error)
	ReloadList(ctx context.Context) error
	ActivateChannel(ctx context.Context, id string) (Channel, error)
	PauseChannel(ctx context.Context, id string) (Channel, error)
	NewChannelDraft(ctx context.Context) (Channel, error)
	GetChannel(ctx context.Context, id string) (Channel, error)
	CreateChannel(ctx context.Context, candidate Channel) error
	UpdateChannel(ctx context.Context, candidate Channel) error
	DeleteChannel(ctx context.Context, id string) error
	MoveChannelUp(ctx context.Context, id string) error
	MoveChannelDown(ctx context.Context, id string) error
}
