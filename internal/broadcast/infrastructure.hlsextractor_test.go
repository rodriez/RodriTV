package broadcast_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rodriez/RodriTV/internal/broadcast"
	"github.com/stretchr/testify/suite"
)

const segmentLength = 100 * time.Millisecond

// fakeOrigin is a live source whose /live redirects to a token that expires.
type fakeOrigin struct {
	mu       sync.Mutex
	started  time.Time
	lifetime time.Duration
	tokens   []time.Time
	down     bool
}

func (o *fakeOrigin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.down {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if r.URL.Path == "/live" {
		o.tokens = append(o.tokens, time.Now())
		http.Redirect(w, r, fmt.Sprintf("/t/%d/index.m3u8", len(o.tokens)-1), http.StatusFound)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	token, _ := strconv.Atoi(parts[1])
	if time.Since(o.tokens[token]) > o.lifetime {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if parts[2] != "index.m3u8" {
		fmt.Fprint(w, strings.TrimSuffix(parts[2], ".ts"))
		return
	}

	last := int(time.Since(o.started) / segmentLength)
	first := max(0, last-4)
	fmt.Fprintf(w, "#EXTM3U\n#EXT-X-MEDIA-SEQUENCE:%d\n", first)
	for i := first; i <= last; i++ {
		fmt.Fprintf(w, "#EXTINF:0.1,\n%d.ts\n", i)
	}
}

func (o *fakeOrigin) resolutions() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.tokens)
}

// recorder keeps every segment the timeline numbers.
type recorder struct {
	*broadcast.Timeline
	segments []broadcast.Segment
}

// Ingest is only called by the goroutine running Extract.
func (r *recorder) Ingest(batch []broadcast.Candidate, initial bool) {
	r.Timeline.Ingest(batch, initial)
	for {
		segment, ok := r.Timeline.Segment(int64(len(r.segments)))
		if !ok {
			return
		}
		r.segments = append(r.segments, segment)
	}
}

type HLSExtractorTestSuite struct {
	suite.Suite
	origin    *fakeOrigin
	server    *httptest.Server
	extractor broadcast.HLSExtractor
	sink      *recorder
}

func TestHLSExtractor(t *testing.T) {
	suite.Run(t, new(HLSExtractorTestSuite))
}

func (s *HLSExtractorTestSuite) SetupTest() {
	s.origin = &fakeOrigin{started: time.Now(), lifetime: time.Hour}
	s.server = httptest.NewServer(s.origin)
	s.extractor = broadcast.NewHLSExtractor(s.server.Client(), broadcast.HLSTiming{
		PollInterval:      40 * time.Millisecond,
		StallTimeout:      time.Second,
		SegmentRetryDelay: 5 * time.Millisecond,
		BackoffMin:        10 * time.Millisecond,
		BackoffMax:        20 * time.Millisecond,
		MaxFailedSessions: 3,
	})
	s.sink = &recorder{Timeline: broadcast.NewTimeline(0, broadcast.Notice{})}
}

func (s *HLSExtractorTestSuite) TearDownTest() {
	s.server.Close()
}

func (s *HLSExtractorTestSuite) extract(signal broadcast.Signal, duration time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()
	signal.URL = s.server.URL + "/live"

	return s.extractor.Extract(ctx, signal, s.sink)
}

// assertContinuous checks that no segment was repeated or skipped.
func (s *HLSExtractorTestSuite) assertContinuous(atLeast int) {
	s.Require().GreaterOrEqual(len(s.sink.segments), atLeast)
	first, err := strconv.Atoi(string(s.sink.segments[0].Data))
	s.Require().NoError(err)

	for i, segment := range s.sink.segments {
		s.Equal(strconv.Itoa(first+i), string(segment.Data))
		s.False(segment.Discontinuity)
	}
}

func (s *HLSExtractorTestSuite) TestRefreshBeforeExpirationIsContinuous() {
	s.origin.lifetime = 600 * time.Millisecond

	s.extract(broadcast.Signal{NeedRefresh: true, RefreshRate: 400 * time.Millisecond}, 2*time.Second)

	s.assertContinuous(15)
	s.InDelta(5, s.origin.resolutions(), 2)
}

func (s *HLSExtractorTestSuite) TestWithoutRefreshTheResolvedAddressIsReused() {
	s.extract(broadcast.Signal{}, time.Second)

	s.assertContinuous(8)
	s.Equal(1, s.origin.resolutions())
}

func (s *HLSExtractorTestSuite) TestExpirationBeforeRefreshResolvesAgain() {
	s.origin.lifetime = 400 * time.Millisecond

	s.extract(broadcast.Signal{NeedRefresh: true, RefreshRate: time.Hour}, 1500*time.Millisecond)

	s.assertContinuous(10)
	s.Greater(s.origin.resolutions(), 1)
}

func (s *HLSExtractorTestSuite) TestSignalLost() {
	s.origin.down = true

	err := s.extract(broadcast.Signal{}, time.Second)

	s.ErrorIs(err, broadcast.ErrSignalLost)
}

func (s *HLSExtractorTestSuite) TestSupportsOnlySignalsWithoutBrowser() {
	s.True(s.extractor.Supports(broadcast.Signal{}))
	s.False(s.extractor.Supports(broadcast.Signal{NeedBrowser: true}))
}

// twoSources is a channel whose two signals are fake origins.
type twoSources []broadcast.Signal

func (signals twoSources) Signals(string) ([]broadcast.Signal, error) {
	return signals, nil
}

func (s *HLSExtractorTestSuite) TestBroadcastSwitchesToTheSecondSourceWhenTheFirstIsCut() {
	backup := &fakeOrigin{started: s.origin.started, lifetime: time.Hour}
	backupServer := httptest.NewServer(backup)
	defer backupServer.Close()
	source := twoSources{
		{URL: s.server.URL + "/live", Priority: 1},
		{URL: backupServer.URL + "/live", Priority: 2},
	}
	extractor := s.extractor // the broadcast may outlive this test
	service := broadcast.NewService(source, broadcast.Notice{}, broadcast.Timing{IdleTimeout: time.Hour, RetryDelay: time.Second}, &extractor)
	defer service.StopIdle(time.Now().Add(2 * time.Hour))
	_, err := service.Window("a")
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		_, err := service.Segment("a", 0)
		return err == nil
	}, 3*time.Second, 20*time.Millisecond)

	s.origin.mu.Lock()
	s.origin.down = true
	s.origin.mu.Unlock()

	s.Eventually(func() bool {
		window, err := service.Window("a")
		if err != nil || len(window.Segments) == 0 || backup.resolutions() == 0 {
			return false
		}
		last := window.Segments[len(window.Segments)-1]
		return last.CumDiscontinuities == 1
	}, 3*time.Second, 20*time.Millisecond)
}
