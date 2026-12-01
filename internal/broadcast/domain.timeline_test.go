package broadcast_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/rodriez/RodriTV/internal/broadcast"
	"github.com/stretchr/testify/suite"
)

type TimelineTestSuite struct {
	suite.Suite
}

func TestTimeline(t *testing.T) {
	suite.Run(t, new(TimelineTestSuite))
}

func (s *TimelineTestSuite) batch(from, to int) []broadcast.Candidate {
	batch := []broadcast.Candidate{}
	for i := from; i <= to; i++ {
		batch = append(batch, broadcast.Candidate{Duration: 4, Keys: []string{fmt.Sprint(i)}, Data: []byte(fmt.Sprint(i))})
	}

	return batch
}

func (s *TimelineTestSuite) data(window broadcast.Window) []string {
	data := []string{}
	for _, seg := range window.Segments {
		data = append(data, string(seg.Data))
	}

	return data
}

func (s *TimelineTestSuite) TestOverlappingConnectionDoesNotRepeatSegments() {
	timeline := broadcast.NewTimeline(0, broadcast.Notice{})

	timeline.Ingest(s.batch(1, 3), true)
	timeline.Ingest(s.batch(2, 5), true)
	window, ok := timeline.Window()

	s.Require().True(ok)
	s.Equal([]string{"1", "2", "3", "4", "5"}, s.data(window))
	s.Zero(window.Segments[3].CumDiscontinuities)
}

func (s *TimelineTestSuite) TestConnectionWithoutOverlapMarksDiscontinuity() {
	timeline := broadcast.NewTimeline(0, broadcast.Notice{})

	timeline.Ingest(s.batch(1, 2), true)
	timeline.Ingest(s.batch(10, 11), true)
	window, ok := timeline.Window()

	s.Require().True(ok)
	s.True(window.Segments[2].Discontinuity)
	s.False(window.Segments[3].Discontinuity)
}

func (s *TimelineTestSuite) TestAnotherSourceWithTheSameKeysIsNotDiscarded() {
	timeline := broadcast.NewTimeline(0, broadcast.Notice{})

	timeline.Ingest(s.batch(1, 2), true)
	timeline.ForgetSource()
	timeline.Ingest(s.batch(1, 2), true)
	window, ok := timeline.Window()

	s.Require().True(ok)
	s.Equal([]string{"1", "2", "1", "2"}, s.data(window))
	s.True(window.Segments[2].Discontinuity)
}

func (s *TimelineTestSuite) TestBufferHoldsVideoBack() {
	timeline := broadcast.NewTimeline(8*time.Second, broadcast.Notice{})

	timeline.Ingest(s.batch(1, 2), true)
	_, readyBefore := timeline.Window()
	timeline.Ingest(s.batch(3, 3), false)
	window, readyAfter := timeline.Window()

	s.False(readyBefore)
	s.Require().True(readyAfter)
	s.Equal([]string{"1"}, s.data(window))
}

func (s *TimelineTestSuite) TestOldSegmentsAreEvicted() {
	timeline := broadcast.NewTimeline(0, broadcast.Notice{})

	timeline.Ingest(s.batch(1, 6), true)
	timeline.Ingest(s.batch(7, 20), false)
	window, _ := timeline.Window()
	_, oldFound := timeline.Segment(0)

	s.Len(window.Segments, 6)
	s.False(oldFound)
}

// notice has two segments, so its loop starts over on the third one.
func (s *TimelineTestSuite) notice(segmentDuration time.Duration) broadcast.Notice {
	return broadcast.Notice{Segments: [][]byte{[]byte("n0"), []byte("n1")}, SegmentDuration: segmentDuration}
}

func (s *TimelineTestSuite) TestNoticeIsOfferedAtOnceInALoop() {
	timeline := broadcast.NewTimeline(0, s.notice(time.Hour))

	window, ok := timeline.Window()

	s.Require().True(ok)
	s.Equal([]string{"n0", "n1", "n0"}, s.data(window))
	s.True(window.Segments[2].Discontinuity)
	s.Zero(window.DiscontinuitySequence)
	s.Equal(3600, window.TargetDuration)
}

func (s *TimelineTestSuite) TestNoticeAdvancesWithTime() {
	timeline := broadcast.NewTimeline(0, s.notice(10*time.Millisecond))

	time.Sleep(100 * time.Millisecond)
	window, ok := timeline.Window()

	s.Require().True(ok)
	s.Len(window.Segments, 6)
	s.Positive(window.MediaSequence)
	s.Positive(window.DiscontinuitySequence)
}

func (s *TimelineTestSuite) TestSignalContinuesAfterTheNotice() {
	timeline := broadcast.NewTimeline(0, s.notice(time.Hour))

	timeline.Ingest(s.batch(1, 2), true)
	window, ok := timeline.Window()
	first, found := timeline.Segment(3)

	s.Require().True(ok)
	s.Equal([]string{"n0", "n1", "n0", "1", "2"}, s.data(window))
	s.Require().True(found)
	s.Equal("1", string(first.Data))
	s.Equal(int64(3), first.Seq)
	s.True(first.Discontinuity)
	s.Equal(int64(2), first.CumDiscontinuities)
	s.False(window.Segments[4].Discontinuity)
	s.Equal(int64(4), window.Segments[4].Seq)
}

func (s *TimelineTestSuite) TestNoticeStopsOnceTheSignalIsReady() {
	timeline := broadcast.NewTimeline(0, s.notice(10*time.Millisecond))
	timeline.Ingest(s.batch(1, 6), true)
	before, _ := timeline.Window()

	time.Sleep(50 * time.Millisecond)
	after, _ := timeline.Window()

	s.Equal([]string{"1", "2", "3", "4", "5", "6"}, s.data(after))
	s.Equal(before.MediaSequence, after.MediaSequence)
	s.Equal(before.DiscontinuitySequence, after.DiscontinuitySequence)
}

func (s *TimelineTestSuite) TestNoticeStaysWhileTheBufferFills() {
	timeline := broadcast.NewTimeline(8*time.Second, s.notice(time.Hour))

	timeline.Ingest(s.batch(1, 2), true)
	filling, _ := timeline.Window()
	timeline.Ingest(s.batch(3, 3), false)
	filled, _ := timeline.Window()

	s.Equal([]string{"n0", "n1", "n0"}, s.data(filling))
	s.Equal([]string{"n0", "n1", "n0", "1"}, s.data(filled))
}
