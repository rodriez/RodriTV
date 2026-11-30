package broadcast

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Timing holds the times that rule the broadcasts.
type Timing struct {
	// IdleTimeout stops a broadcast without viewers.
	IdleTimeout time.Duration
	// ReadyMargin is added to the buffer delay while waiting for the first video.
	ReadyMargin time.Duration
	// RetryDelay is the wait after every signal of a channel failed.
	RetryDelay time.Duration
}

// DefaultTiming returns the production times.
func DefaultTiming() Timing {
	return Timing{
		IdleTimeout: time.Hour,
		ReadyMargin: 15 * time.Second,
		RetryDelay:  30 * time.Second,
	}
}

// playable is a signal with the extractor that handles it.
type playable struct {
	signal    Signal
	extractor ExtractorGateway
}

// trackedSink records whether an extraction delivered any video.
type trackedSink struct {
	*Timeline
	delivered atomic.Bool
}

// Ingest adds the batch to the timeline.
//
// Parameters:
//   - batch: segments in source order.
//   - initial: whether it is the first batch of a source connection.
func (sink *trackedSink) Ingest(batch []Candidate, initial bool) {
	if hasData(batch) {
		sink.delivered.Store(true)
	}
	sink.Timeline.Ingest(batch, initial)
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
	signals, err := srv.playables(channelID)
	if err != nil {
		return Window{}, err
	}

	// The whole channel uses its largest buffer: changing the delay while
	// switching signals could freeze the viewers.
	var bufferDelay time.Duration
	for _, p := range signals {
		bufferDelay = max(bufferDelay, p.signal.BufferDelay())
	}

	timeline := srv.turnOn(channelID, signals, bufferDelay)

	timeout := time.After(bufferDelay + srv.timing.ReadyMargin)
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

// playables finds the signals of the channel that some extractor supports.
//
// Parameters:
//   - channelID: channel identifier.
//
// Returns them ordered by priority, or ErrChannelNotPlayable if there are none.
func (srv *Service) playables(channelID string) ([]playable, error) {
	signals, err := srv.source.Signals(channelID)
	if err != nil {
		return nil, err
	}

	signals = slices.Clone(signals)
	slices.SortStableFunc(signals, func(a, b Signal) int {
		return cmp.Compare(a.Priority, b.Priority)
	})

	var found []playable
	for _, signal := range signals {
		for _, extractor := range srv.extractors {
			if extractor.Supports(signal) {
				found = append(found, playable{signal: signal, extractor: extractor})
				break
			}
		}
	}

	if len(found) == 0 {
		return nil, ErrChannelNotPlayable
	}

	return found, nil
}

// turnOn starts the broadcast of the channel if it is off.
//
// Parameters:
//   - channelID: channel identifier.
//   - signals: playable signals, by priority.
//   - bufferDelay: video held back before delivering it.
//
// Returns the timeline of the broadcast.
func (srv *Service) turnOn(channelID string, signals []playable, bufferDelay time.Duration) *Timeline {
	srv.mu.Lock()
	defer srv.mu.Unlock()

	if running, ok := srv.relays[channelID]; ok {
		running.lastSeen = time.Now()
		return running.timeline
	}

	// The broadcast outlives the request that started it.
	ctx, cancel := context.WithCancel(context.Background())
	started := &relay{
		timeline: NewTimeline(bufferDelay),
		cancel:   cancel,
		lastSeen: time.Now(),
	}
	srv.relays[channelID] = started

	slog.Info("starting broadcast", "channel", channelID)
	go srv.run(ctx, channelID, signals, started.timeline)

	return started.timeline
}

// run keeps the channel on air. The signal in use is kept until it fails; then
// the next one by priority is used, going back to the first after the last.
// When all of them fail in a row without video, it waits and starts over from
// the first.
//
// Parameters:
//   - ctx: canceled when the broadcast stops.
//   - channelID: channel identifier.
//   - signals: playable signals, by priority.
//   - timeline: destination of the segments.
func (srv *Service) run(ctx context.Context, channelID string, signals []playable, timeline *Timeline) {
	current, failed := 0, 0

	for {
		sink := &trackedSink{Timeline: timeline}
		err := signals[current].extractor.Extract(ctx, signals[current].signal, sink)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("signal lost", "channel", channelID, "priority", signals[current].signal.Priority, "error", err)

		if sink.delivered.Load() {
			failed = 0
		} else {
			failed++
		}

		next := (current + 1) % len(signals)
		if failed >= len(signals) {
			slog.Error("every signal failed, waiting", "channel", channelID, "delay", srv.timing.RetryDelay)
			select {
			case <-ctx.Done():
				return
			case <-time.After(srv.timing.RetryDelay):
			}
			next, failed = 0, 0
		}

		if next != current {
			timeline.ForgetSource()
			current = next
		}
	}
}
