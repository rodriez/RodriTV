package broadcast_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/rodriez/RodriTV/internal/broadcast"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type ServiceTestSuite struct {
	suite.Suite
	source    *MockSignalSourceGateway
	extractor *MockExtractorGateway
	service   broadcast.Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(ServiceTestSuite))
}

func (s *ServiceTestSuite) SetupTest() {
	ctrl := gomock.NewController(s.T())
	s.source = NewMockSignalSourceGateway(ctrl)
	s.extractor = NewMockExtractorGateway(ctrl)
	timing := broadcast.Timing{IdleTimeout: time.Hour, ReadyMargin: 200 * time.Millisecond, RetryDelay: time.Millisecond}
	s.service = broadcast.NewService(s.source, timing, s.extractor)
}

func (s *ServiceTestSuite) TearDownTest() {
	s.service.StopIdle(time.Now().Add(2 * time.Hour))
}

func (s *ServiceTestSuite) givenPlayableChannel() {
	s.source.EXPECT().Signals("a").Return([]broadcast.Signal{{URL: "u", Priority: 1}}, nil).AnyTimes()
	s.extractor.EXPECT().Supports(gomock.Any()).Return(true).AnyTimes()
}

// deliverOneSegment extracts a segment and stays running until canceled.
func deliverOneSegment(ctx context.Context, _ broadcast.Signal, sink broadcast.SegmentSinkGateway) error {
	sink.Ingest([]broadcast.Candidate{{Duration: 4, Keys: []string{"1"}, Data: []byte("video")}}, true)
	<-ctx.Done()
	return ctx.Err()
}

func (s *ServiceTestSuite) TestViewersShareOneBroadcast() {
	s.givenPlayableChannel()
	s.extractor.EXPECT().Extract(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(deliverOneSegment).Times(1)

	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			_, err := s.service.Window(context.Background(), "a")
			s.NoError(err)
		})
	}
	wg.Wait()
	segment, err := s.service.Segment("a", 0)

	s.NoError(err)
	s.Equal("video", string(segment.Data))
}

func (s *ServiceTestSuite) TestIdleBroadcastIsStopped() {
	s.givenPlayableChannel()
	stopped := make(chan struct{})
	s.extractor.EXPECT().Extract(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, signal broadcast.Signal, sink broadcast.SegmentSinkGateway) error {
			defer close(stopped)
			return deliverOneSegment(ctx, signal, sink)
		})
	_, err := s.service.Window(context.Background(), "a")
	s.Require().NoError(err)

	s.service.StopIdle(time.Now().Add(59 * time.Minute))
	_, errBefore := s.service.Segment("a", 0)
	s.service.StopIdle(time.Now().Add(61 * time.Minute))
	_, errAfter := s.service.Segment("a", 0)

	s.NoError(errBefore)
	s.ErrorIs(errAfter, broadcast.ErrSegmentNotFound)
	select {
	case <-stopped:
	case <-time.After(time.Second):
		s.Fail("extractor not canceled")
	}
}

func (s *ServiceTestSuite) TestLostSignalIsRetried() {
	s.givenPlayableChannel()
	gomock.InOrder(
		s.extractor.EXPECT().Extract(gomock.Any(), gomock.Any(), gomock.Any()).Return(broadcast.ErrSignalLost),
		s.extractor.EXPECT().Extract(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(deliverOneSegment),
	)

	_, err := s.service.Window(context.Background(), "a")

	s.NoError(err)
}

func (s *ServiceTestSuite) TestLowestPrioritySupportedSignalIsUsed() {
	browser := broadcast.Signal{URL: "web", Priority: 1, NeedBrowser: true}
	second := broadcast.Signal{URL: "second", Priority: 2}
	s.source.EXPECT().Signals("a").Return([]broadcast.Signal{{URL: "third", Priority: 3}, second, browser}, nil)
	s.extractor.EXPECT().Supports(gomock.Any()).DoAndReturn(func(sig broadcast.Signal) bool { return !sig.NeedBrowser }).AnyTimes()
	s.extractor.EXPECT().Extract(gomock.Any(), second, gomock.Any()).DoAndReturn(deliverOneSegment)

	_, err := s.service.Window(context.Background(), "a")

	s.NoError(err)
}

func (s *ServiceTestSuite) TestWindowWithoutSupportedSignal() {
	s.source.EXPECT().Signals("a").Return([]broadcast.Signal{{URL: "web", NeedBrowser: true}}, nil)
	s.extractor.EXPECT().Supports(gomock.Any()).Return(false)

	_, err := s.service.Window(context.Background(), "a")

	s.ErrorIs(err, broadcast.ErrChannelNotPlayable)
}

func (s *ServiceTestSuite) TestWindowWithUnpublishedChannel() {
	s.source.EXPECT().Signals("a").Return(nil, broadcast.ErrChannelNotPlayable)

	_, err := s.service.Window(context.Background(), "a")

	s.ErrorIs(err, broadcast.ErrChannelNotPlayable)
}

func (s *ServiceTestSuite) TestWindowWithoutVideoInTime() {
	s.givenPlayableChannel()
	s.extractor.EXPECT().Extract(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, _ broadcast.Signal, _ broadcast.SegmentSinkGateway) error {
			<-ctx.Done()
			return ctx.Err()
		})

	_, err := s.service.Window(context.Background(), "a")

	s.ErrorIs(err, broadcast.ErrNotReady)
}

// givenSignals registers a channel with three signals, listed out of order,
// and records which one each extraction uses.
func (s *ServiceTestSuite) givenSignals(attempts chan<- string, behave func(url string, attempt int) bool) {
	s.source.EXPECT().Signals("a").Return([]broadcast.Signal{
		{URL: "third", Priority: 3},
		{URL: "first", Priority: 1},
		{URL: "second", Priority: 2},
	}, nil).AnyTimes()
	s.extractor.EXPECT().Supports(gomock.Any()).Return(true).AnyTimes()

	count := 0
	s.extractor.EXPECT().Extract(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, signal broadcast.Signal, sink broadcast.SegmentSinkGateway) error {
			count++
			attempt := count
			attempts <- signal.URL
			if behave(signal.URL, attempt) {
				return deliverOneSegment(ctx, signal, sink)
			}
			return broadcast.ErrSignalLost
		}).AnyTimes()
}

func (s *ServiceTestSuite) next(attempts <-chan string) string {
	select {
	case url := <-attempts:
		return url
	case <-time.After(time.Second):
		return "none"
	}
}

func (s *ServiceTestSuite) TestFailoverFollowsPriorityAndKeepsTheWorkingSignal() {
	attempts := make(chan string, 10)
	s.givenSignals(attempts, func(url string, _ int) bool { return url == "second" })

	_, err := s.service.Window(context.Background(), "a")

	s.NoError(err)
	s.Equal("first", s.next(attempts))
	s.Equal("second", s.next(attempts))
	select {
	case url := <-attempts:
		s.Fail("left a working signal for " + url)
	case <-time.After(50 * time.Millisecond):
	}
}

func (s *ServiceTestSuite) TestFailoverGoesBackToTheFirstAfterTheLast() {
	attempts := make(chan string, 100)
	s.givenSignals(attempts, func(url string, attempt int) bool {
		if attempt == 3 { // third delivers and then is lost
			return false
		}
		return attempt == 4
	})

	_, err := s.service.Window(context.Background(), "a")

	s.NoError(err)
	s.Equal("first", s.next(attempts))
	s.Equal("second", s.next(attempts))
	s.Equal("third", s.next(attempts))
	s.Equal("first", s.next(attempts))
}

func (s *ServiceTestSuite) TestWaitsWhenEverySignalFailsAndStartsOver() {
	timing := broadcast.Timing{IdleTimeout: time.Hour, ReadyMargin: time.Second, RetryDelay: 200 * time.Millisecond}
	s.service = broadcast.NewService(s.source, timing, s.extractor)
	attempts := make(chan string, 10)
	s.givenSignals(attempts, func(_ string, attempt int) bool { return attempt == 4 })
	started := time.Now()

	_, err := s.service.Window(context.Background(), "a")

	s.NoError(err)
	s.GreaterOrEqual(time.Since(started), 200*time.Millisecond)
	s.Equal("first", s.next(attempts))
	s.Equal("second", s.next(attempts))
	s.Equal("third", s.next(attempts))
	s.Equal("first", s.next(attempts))
}
