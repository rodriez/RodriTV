package broadcast

// Candidate is a segment obtained by an extractor, not yet deduplicated.
type Candidate struct {
	Duration float64
	// Keys identify the segment; it is a duplicate if any of them was seen.
	Keys []string
	// Data is nil when the extractor already knew it was a duplicate.
	Data        []byte
	ContentType string
}

// Segment is a segment of a broadcast, with its own numbering.
type Segment struct {
	Seq           int64
	Duration      float64
	Discontinuity bool
	// CumDiscontinuities counts the discontinuities up to this segment.
	CumDiscontinuities int64
	Data               []byte
	ContentType        string
}

// Window is the part of a broadcast currently offered to the viewers.
type Window struct {
	MediaSequence         int64
	DiscontinuitySequence int64
	TargetDuration        int
	Segments              []Segment
}
