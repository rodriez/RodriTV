package broadcast

import "time"

// initialNoticeSegments are offered as soon as a broadcast starts, so a player
// has enough video to begin at once.
const initialNoticeSegments = 3

// Notice is a video of our own, broadcast in a loop instead of a signal.
type Notice struct {
	// Segments are consecutive pieces of MPEG-TS video.
	Segments [][]byte
	// SegmentDuration is how long each of them lasts.
	SegmentDuration time.Duration
}

// Empty reports whether there is no video.
func (notice *Notice) Empty() bool {
	return len(notice.Segments) == 0 || notice.SegmentDuration <= 0
}

// offered is how many segments have been offered after the given time on air,
// looping over the video.
//
// Parameters:
//   - elapsed: time since the broadcast started.
//
// Returns the count, or zero without video.
func (notice *Notice) offered(elapsed time.Duration) int64 {
	if notice.Empty() {
		return 0
	}

	return initialNoticeSegments + int64(elapsed/notice.SegmentDuration)
}

// segment builds the notice segment with the given number. Every time the loop
// starts over its timestamps go back, so it is marked as a discontinuity.
//
// Parameters:
//   - seq: number of the segment in the broadcast.
//
// Returns the segment.
func (notice *Notice) segment(seq int64) Segment {
	length := int64(len(notice.Segments))

	return Segment{
		Seq:                seq,
		Duration:           notice.SegmentDuration.Seconds(),
		Discontinuity:      seq > 0 && seq%length == 0,
		CumDiscontinuities: seq / length,
		Data:               notice.Segments[seq%length],
		ContentType:        "video/mp2t",
	}
}
