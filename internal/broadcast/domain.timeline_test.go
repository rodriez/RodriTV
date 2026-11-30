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
	timeline := broadcast.NewTimeline(0)

	timeline.Ingest(s.batch(1, 3), true)
	timeline.Ingest(s.batch(2, 5), true)
	window, ok := timeline.Window()

	s.Require().True(ok)
	s.Equal([]string{"1", "2", "3", "4", "5"}, s.data(window))
	s.Zero(window.Segments[3].CumDiscontinuities)
}

func (s *TimelineTestSuite) TestConnectionWithoutOverlapMarksDiscontinuity() {
	timeline := broadcast.NewTimeline(0)

	timeline.Ingest(s.batch(1, 2), true)
	timeline.Ingest(s.batch(10, 11), true)
	window, ok := timeline.Window()

	s.Require().True(ok)
	s.True(window.Segments[2].Discontinuity)
	s.False(window.Segments[3].Discontinuity)
}

func (s *TimelineTestSuite) TestAnotherSourceWithTheSameKeysIsNotDiscarded() {
	timeline := broadcast.NewTimeline(0)

	timeline.Ingest(s.batch(1, 2), true)
	timeline.ForgetSource()
	timeline.Ingest(s.batch(1, 2), true)
	window, ok := timeline.Window()

	s.Require().True(ok)
	s.Equal([]string{"1", "2", "1", "2"}, s.data(window))
	s.True(window.Segments[2].Discontinuity)
}

func (s *TimelineTestSuite) TestBufferHoldsVideoBack() {
	timeline := broadcast.NewTimeline(8 * time.Second)

	timeline.Ingest(s.batch(1, 2), true)
	_, readyBefore := timeline.Window()
	timeline.Ingest(s.batch(3, 3), false)
	window, readyAfter := timeline.Window()

	s.False(readyBefore)
	s.Require().True(readyAfter)
	s.Equal([]string{"1"}, s.data(window))
}

func (s *TimelineTestSuite) TestOldSegmentsAreEvicted() {
	timeline := broadcast.NewTimeline(0)

	timeline.Ingest(s.batch(1, 6), true)
	timeline.Ingest(s.batch(7, 20), false)
	window, _ := timeline.Window()
	_, oldFound := timeline.Segment(0)

	s.Len(window.Segments, 6)
	s.False(oldFound)
}
