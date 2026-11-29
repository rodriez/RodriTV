package broadcast

import "context"

//go:generate mockgen -source=api.gateways.go -destination=api.gateways_test.go -package=broadcast_test

// BroadcastServiceGateway is the port the handler uses to play channels.
type BroadcastServiceGateway interface {
	Window(ctx context.Context, channelID string) (Window, error)
	Segment(channelID string, seq int64) (Segment, error)
}
