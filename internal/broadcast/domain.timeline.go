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
// back the buffered video and numbers what is delivered. Until the signal has
// video to deliver it offers the notice, and the signal continues its
// numbering. It is safe for concurrent use.
type Timeline struct {
	mu          sync.RWMutex
	bufferDelay time.Duration
	notice      Notice
	started     time.Time
	live        bool      // the signal replaced the notice
	noticeCount int64     // notice segments offered, fixed once live
	segments    []Segment // increasing Seq, trimmed only at the front
	nextSeq     int64
	cumDisc     int64
	pendingDisc bool
	maxDuration float64
	seen        map[string]struct{}
	seenOrder   []string
}

// NewTimeline creates an empty Timeline.
//
// Parameters:
//   - bufferDelay: video held back before delivering it.
//   - notice: video offered until the signal is ready; it may be empty.
//
// Returns the timeline, by pointer because it holds a lock.
func NewTimeline(bufferDelay time.Duration, notice Notice) *Timeline {
	return &Timeline{
		bufferDelay: bufferDelay,
		notice:      notice,
		started:     time.Now(),
		seen:        make(map[string]struct{}),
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

	if !tl.live && tl.publishedEnd() >= 0 {
		tl.noticeCount = tl.notice.offered(time.Since(tl.started))
		tl.live = true
	}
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

// Window returns the segments currently offered. The boolean is false while
// there is nothing to deliver, which only happens without a notice.
func (tl *Timeline) Window() (Window, bool) {
	tl.mu.RLock()
	defer tl.mu.RUnlock()

	// Numbers below noticeCount belong to the notice; the signal follows.
	noticeCount := tl.noticeCount
	if !tl.live {
		noticeCount = tl.notice.offered(time.Since(tl.started))
	}

	last := noticeCount - 1
	if end := tl.publishedEnd(); end >= 0 {
		last = noticeCount + tl.segments[end].Seq
	}
	if last < 0 {
		return Window{}, false
	}

	var segments []Segment
	for seq := max(0, last-windowSize+1); seq <= last; seq++ {
		if segment, ok := tl.segment(seq, noticeCount); ok {
			segments = append(segments, segment)
		}
	}

	discSeq := segments[0].CumDiscontinuities
	if segments[0].Discontinuity {
		discSeq-- // its own tag is still listed
	}

	longest := max(tl.maxDuration, tl.notice.SegmentDuration.Seconds())

	return Window{
		MediaSequence:         segments[0].Seq,
		DiscontinuitySequence: discSeq,
		TargetDuration:        max(1, int(math.Ceil(longest))),
		Segments:              segments,
	}, true
}

// Segment looks up a retained segment, of the notice or of the signal.
//
// Parameters:
//   - seq: number of the segment in this broadcast.
//
// Returns the segment and whether it was found.
func (tl *Timeline) Segment(seq int64) (Segment, bool) {
	tl.mu.RLock()
	defer tl.mu.RUnlock()

	noticeCount := tl.noticeCount
	if !tl.live {
		noticeCount = tl.notice.offered(time.Since(tl.started))
	}

	return tl.segment(seq, noticeCount)
}

// segment looks up a segment by its number in the broadcast. The lock must be
// held.
//
// Parameters:
//   - seq: number of the segment.
//   - noticeCount: notice segments that precede the signal.
//
// Returns the segment and whether it was found.
func (tl *Timeline) segment(seq, noticeCount int64) (Segment, bool) {
	if seq < 0 {
		return Segment{}, false
	}
	if seq < noticeCount {
		return tl.notice.segment(seq), true
	}

	for _, s := range tl.segments {
		if s.Seq != seq-noticeCount {
			continue
		}

		if noticeCount > 0 {
			// The signal is a discontinuity after the notice, and keeps counting
			// from the ones the notice had.
			s.Discontinuity = s.Discontinuity || s.Seq == 0
			s.CumDiscontinuities += tl.notice.segment(noticeCount-1).CumDiscontinuities + 1
			s.Seq = seq
		}

		return s, true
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
