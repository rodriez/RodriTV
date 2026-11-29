package broadcast

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// Timing holds the times that rule the broadcasts.
type Timing struct {
	// IdleTimeout stops a broadcast without viewers.
	IdleTimeout time.Duration
	// ReadyMargin is added to the buffer delay while waiting for the first video.
	ReadyMargin time.Duration
	// RetryDelay separates the attempts on a lost signal.
	RetryDelay time.Duration
}

// DefaultTiming returns the production times.
func DefaultTiming() Timing {
	return Timing{
		IdleTimeout: time.Hour,
		ReadyMargin: 15 * time.Second,
		RetryDelay:  5 * time.Second,
	}
}

// relay is the running broadcast of one channel.
type relay struct {
	timeline *Timeline
	cancel   context.CancelFunc
	lastSeen time.Time
}

// Service keeps one broadcast per channel, shared by all its viewers.
type Service struct {
	source     SignalSourceGateway
	extractors []ExtractorGateway
	timing     Timing
	mu         sync.Mutex
	relays     map[string]*relay
}

// NewService creates a Service.
//
// Parameters:
//   - source: where the signals of a channel are found.
//   - timing: times that rule the broadcasts.
//   - extractors: the first one supporting a signal is used.
//
// Returns a Service with every channel off.
func NewService(source SignalSourceGateway, timing Timing, extractors ...ExtractorGateway) Service {
	return Service{
		source:     source,
		extractors: extractors,
		timing:     timing,
		relays:     make(map[string]*relay),
	}
}

// Window turns the channel on if needed and returns what it is offering,
// waiting for the first video.
//
// Parameters:
//   - ctx: request context.
//   - channelID: channel identifier.
//
// Returns the window, ErrChannelNotPlayable, or ErrNotReady if no video
// arrives in time.
func (srv *Service) Window(ctx context.Context, channelID string) (Window, error) {
	signal, extractor, err := srv.choose(channelID)
	if err != nil {
		return Window{}, err
	}

	timeline := srv.turnOn(channelID, signal, extractor)

	timeout := time.After(signal.BufferDelay() + srv.timing.ReadyMargin)
	for {
		updated := timeline.Updated()
		if window, ok := timeline.Window(); ok {
			return window, nil
		}

		select {
		case <-updated:
		case <-timeout:
			return Window{}, ErrNotReady
		case <-ctx.Done():
			return Window{}, ErrNotReady
		}
	}
}

// Segment returns a segment of a running broadcast.
//
// Parameters:
//   - channelID: channel identifier.
//   - seq: number of the segment.
//
// Returns the segment, or ErrSegmentNotFound.
func (srv *Service) Segment(channelID string, seq int64) (Segment, error) {
	srv.mu.Lock()
	running, ok := srv.relays[channelID]
	if ok {
		running.lastSeen = time.Now()
	}
	srv.mu.Unlock()

	if !ok {
		return Segment{}, ErrSegmentNotFound
	}

	segment, found := running.timeline.Segment(seq)
	if !found {
		return Segment{}, ErrSegmentNotFound
	}

	return segment, nil
}

// StopIdle stops the broadcasts without viewers for the idle timeout.
//
// Parameters:
//   - now: current time.
func (srv *Service) StopIdle(now time.Time) {
	srv.mu.Lock()
	defer srv.mu.Unlock()

	for id, running := range srv.relays {
		if now.Sub(running.lastSeen) >= srv.timing.IdleTimeout {
			slog.Info("stopping idle broadcast", "channel", id)
			running.cancel()
			delete(srv.relays, id)
		}
	}
}

// choose picks the signal with the lowest priority that some extractor supports.
//
// Parameters:
//   - channelID: channel identifier.
//
// Returns the signal and its extractor, or ErrChannelNotPlayable.
func (srv *Service) choose(channelID string) (Signal, ExtractorGateway, error) {
	signals, err := srv.source.Signals(channelID)
	if err != nil {
		return Signal{}, nil, err
	}

	signals = slices.Clone(signals)
	slices.SortStableFunc(signals, func(a, b Signal) int {
		return cmp.Compare(a.Priority, b.Priority)
	})

	for _, signal := range signals {
		for _, extractor := range srv.extractors {
			if extractor.Supports(signal) {
				return signal, extractor, nil
			}
		}
	}

	return Signal{}, nil, ErrChannelNotPlayable
}

// turnOn starts the broadcast of the channel if it is off.
//
// Parameters:
//   - channelID: channel identifier.
//   - signal: signal to broadcast.
//   - extractor: extractor of the signal.
//
// Returns the timeline of the broadcast.
func (srv *Service) turnOn(channelID string, signal Signal, extractor ExtractorGateway) *Timeline {
	srv.mu.Lock()
	defer srv.mu.Unlock()

	if running, ok := srv.relays[channelID]; ok {
		running.lastSeen = time.Now()
		return running.timeline
	}

	// The broadcast outlives the request that started it.
	ctx, cancel := context.WithCancel(context.Background())
	started := &relay{
		timeline: NewTimeline(signal.BufferDelay()),
		cancel:   cancel,
		lastSeen: time.Now(),
	}
	srv.relays[channelID] = started

	slog.Info("starting broadcast", "channel", channelID)
	go srv.run(ctx, channelID, signal, extractor, started.timeline)

	return started.timeline
}

// run extracts the signal, retrying it while the broadcast is on.
//
// Parameters:
//   - ctx: canceled when the broadcast stops.
//   - channelID: channel identifier.
//   - signal: signal to extract.
//   - extractor: extractor of the signal.
//   - sink: destination of the segments.
func (srv *Service) run(ctx context.Context, channelID string, signal Signal, extractor ExtractorGateway, sink SegmentSinkGateway) {
	for {
		err := extractor.Extract(ctx, signal, sink)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("signal lost, retrying", "channel", channelID, "error", err)

		select {
		case <-ctx.Done():
			return
		case <-time.After(srv.timing.RetryDelay):
		}
	}
}
