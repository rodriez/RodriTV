package broadcast

import (
	"log/slog"
	"math"
	"slices"
	"sync"
	"time"
)

const (
	windowSize         = 6    // segments offered to the viewers
	extraRetained      = 2    // kept for slow viewers
	maxStoredSegments  = 300  // hard memory limit
	maxInitialSegments = 6    // accepted when no overlap can be proven
	maxSeenKeys        = 4000 // remembered deduplication keys
)

// Timeline joins the segments of a broadcast without repeating them, holds
// back the buffered video and numbers what is delivered. It is safe for
// concurrent use.
type Timeline struct {
	mu          sync.RWMutex
	bufferDelay time.Duration
	segments    []Segment // increasing Seq, trimmed only at the front
	nextSeq     int64
	cumDisc     int64
	pendingDisc bool
	maxDuration float64
	seen        map[string]struct{}
	seenOrder   []string
	updated     chan struct{}
}

// NewTimeline creates an empty Timeline.
//
// Parameters:
//   - bufferDelay: video held back before delivering it.
//
// Returns the timeline, by pointer because it holds a lock.
func NewTimeline(bufferDelay time.Duration) *Timeline {
	return &Timeline{
		bufferDelay: bufferDelay,
		seen:        make(map[string]struct{}),
		updated:     make(chan struct{}),
	}
}

// Ingest adds a batch of segments. For an initial batch, everything up to the
// last already seen element is discarded; if there is no overlap, only the
// latest segments are taken and a discontinuity is marked.
//
// Parameters:
//   - batch: segments in source order.
//   - initial: whether it is the first batch of a source connection.
func (tl *Timeline) Ingest(batch []Candidate, initial bool) {
	tl.mu.Lock()
	defer tl.mu.Unlock()

	start := 0
	if initial {
		lastDup := -1
		for i, c := range batch {
			if tl.isSeen(c.Keys) {
				lastDup = i
			}
		}

		if lastDup >= 0 {
			start = lastDup + 1
			tl.pendingDisc = false
		} else {
			start = max(0, len(batch)-maxInitialSegments)
			if tl.nextSeq > 0 {
				slog.Warn("no overlap with the previous connection, marking a discontinuity")
				tl.pendingDisc = true
			}
		}
	}

	for i, c := range batch {
		discarded := i < start || tl.isSeen(c.Keys) || c.Data == nil
		tl.markSeen(c.Keys)
		if !discarded {
			tl.append(c)
		}
	}

	tl.evict()

	close(tl.updated)
	tl.updated = make(chan struct{})
}

// ForgetSource prepares the timeline for another signal, whose segments may be
// identified like those of the previous one: nothing is considered seen and a
// discontinuity is marked.
func (tl *Timeline) ForgetSource() {
	tl.mu.Lock()
	defer tl.mu.Unlock()

	clear(tl.seen)
	tl.seenOrder = nil
	tl.pendingDisc = tl.nextSeq > 0
}

// HasSeen reports whether any of the keys was already ingested.
//
// Parameters:
//   - keys: deduplication keys of a segment.
//
// Returns true if at least one is known.
func (tl *Timeline) HasSeen(keys []string) bool {
	tl.mu.RLock()
	defer tl.mu.RUnlock()

	return tl.isSeen(keys)
}

// Updated returns a channel closed on the next ingestion.
func (tl *Timeline) Updated() <-chan struct{} {
	tl.mu.RLock()
	defer tl.mu.RUnlock()

	return tl.updated
}

// Window returns the segments currently offered. The boolean is false while
// there is nothing to deliver, for instance while the buffer fills up.
func (tl *Timeline) Window() (Window, bool) {
	tl.mu.RLock()
	defer tl.mu.RUnlock()

	end := tl.publishedEnd()
	if end < 0 {
		return Window{}, false
	}

	segments := slices.Clone(tl.segments[max(0, end-windowSize+1) : end+1])

	discSeq := segments[0].CumDiscontinuities
	if segments[0].Discontinuity {
		discSeq-- // its own tag is still listed
	}

	return Window{
		MediaSequence:         segments[0].Seq,
		DiscontinuitySequence: discSeq,
		TargetDuration:        max(1, int(math.Ceil(tl.maxDuration))),
		Segments:              segments,
	}, true
}

// Segment looks up a retained segment.
//
// Parameters:
//   - seq: number of the segment in this broadcast.
//
// Returns the segment and whether it was found.
func (tl *Timeline) Segment(seq int64) (Segment, bool) {
	tl.mu.RLock()
	defer tl.mu.RUnlock()

	for _, s := range tl.segments {
		if s.Seq == seq {
			return s, true
		}
	}

	return Segment{}, false
}

// append numbers and stores a new segment. The lock must be held.
//
// Parameters:
//   - c: segment to store.
func (tl *Timeline) append(c Candidate) {
	disc := tl.pendingDisc
	tl.pendingDisc = false
	if disc {
		tl.cumDisc++
	}

	tl.segments = append(tl.segments, Segment{
		Seq:                tl.nextSeq,
		Duration:           c.Duration,
		Discontinuity:      disc,
		CumDiscontinuities: tl.cumDisc,
		Data:               c.Data,
		ContentType:        c.ContentType,
	})
	tl.nextSeq++
	tl.maxDuration = max(tl.maxDuration, c.Duration)
}

// isSeen reports whether any key is known. The lock must be held.
//
// Parameters:
//   - keys: deduplication keys.
//
// Returns true if at least one is known.
func (tl *Timeline) isSeen(keys []string) bool {
	for _, k := range keys {
		if _, ok := tl.seen[k]; ok {
			return true
		}
	}

	return false
}

// markSeen remembers the keys, forgetting the oldest. The lock must be held.
//
// Parameters:
//   - keys: deduplication keys.
func (tl *Timeline) markSeen(keys []string) {
	for _, k := range keys {
		if _, ok := tl.seen[k]; !ok {
			tl.seen[k] = struct{}{}
			tl.seenOrder = append(tl.seenOrder, k)
		}
	}

	if over := len(tl.seenOrder) - maxSeenKeys; over > 0 {
		for _, k := range tl.seenOrder[:over] {
			delete(tl.seen, k)
		}
		tl.seenOrder = slices.Delete(tl.seenOrder, 0, over)
	}
}

// publishedEnd returns the index of the last segment that can be delivered, or
// -1. It never moves backwards because segments are only appended. The lock
// must be held.
func (tl *Timeline) publishedEnd() int {
	if tl.bufferDelay == 0 {
		return len(tl.segments) - 1
	}

	var behind float64
	for i := len(tl.segments) - 1; i >= 0; i-- {
		if behind >= tl.bufferDelay.Seconds() {
			return i
		}
		behind += tl.segments[i].Duration
	}

	return -1
}

// evict drops the segments no viewer can ask for. The lock must be held.
func (tl *Timeline) evict() {
	keepFrom := 0
	if end := tl.publishedEnd(); end >= 0 {
		keepFrom = end - (windowSize + extraRetained) + 1
	}

	keepFrom = max(keepFrom, len(tl.segments)-maxStoredSegments)
	if keepFrom > 0 {
		tl.segments = slices.Delete(tl.segments, 0, keepFrom)
	}
}
