package broadcast

import "context"

//go:generate mockgen -source=domain.gateways.go -destination=domain.gateways_test.go -package=broadcast_test

// SignalSourceGateway is the port to find the signals of a published channel.
type SignalSourceGateway interface {
	// Signals returns the signals of the channel, or ErrChannelNotPlayable if
	// it is not published.
	Signals(channelID string) ([]Signal, error)
}

// SegmentSinkGateway is where an extractor delivers the segments.
type SegmentSinkGateway interface {
	// Ingest adds a batch of segments in source order. initial marks the first
	// batch of a new connection to the source, which may overlap previous ones.
	Ingest(batch []Candidate, initial bool)
	// HasSeen reports whether any of the keys was already ingested.
	HasSeen(keys []string) bool
}

// ExtractorGateway obtains the segments of a signal.
type ExtractorGateway interface {
	// Supports reports whether this extractor knows how to handle the signal.
	Supports(signal Signal) bool
	// Extract delivers segments to the sink until ctx is canceled or the signal
	// stops responding, in which case it returns an error.
	Extract(ctx context.Context, signal Signal, sink SegmentSinkGateway) error
}
