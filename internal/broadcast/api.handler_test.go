package broadcast_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodriez/RodriTV/internal/broadcast"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type HandlerTestSuite struct {
	suite.Suite
	service *MockBroadcastServiceGateway
	handler broadcast.Handler
}

func TestHandler(t *testing.T) {
	suite.Run(t, new(HandlerTestSuite))
}

func (s *HandlerTestSuite) SetupTest() {
	s.service = NewMockBroadcastServiceGateway(gomock.NewController(s.T()))
	s.handler = broadcast.NewHandler(s.service)
}

func (s *HandlerTestSuite) request(handle http.HandlerFunc, segment string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.SetPathValue("channel_id", "a")
	req.SetPathValue("segment", segment)
	rec := httptest.NewRecorder()

	handle(rec, req)

	return rec
}

func (s *HandlerTestSuite) TestGetPlaylistSuccessfully() {
	s.service.EXPECT().Window(gomock.Any(), "a").Return(broadcast.Window{
		MediaSequence:  7,
		TargetDuration: 4,
		Segments: []broadcast.Segment{
			{Seq: 7, Duration: 4},
			{Seq: 8, Duration: 3.5, Discontinuity: true},
		},
	}, nil)

	rec := s.request(s.handler.GetPlaylist, "")

	s.Equal(http.StatusOK, rec.Code)
	s.Equal("#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:4\n#EXT-X-MEDIA-SEQUENCE:7\n"+
		"#EXT-X-DISCONTINUITY-SEQUENCE:0\n#EXTINF:4.000,\nseg/7.ts\n"+
		"#EXT-X-DISCONTINUITY\n#EXTINF:3.500,\nseg/8.ts\n", rec.Body.String())
}

func (s *HandlerTestSuite) TestGetPlaylistWithUnplayableChannel() {
	s.service.EXPECT().Window(gomock.Any(), "a").Return(broadcast.Window{}, broadcast.ErrChannelNotPlayable)

	rec := s.request(s.handler.GetPlaylist, "")

	s.Equal(http.StatusNotFound, rec.Code)
}

func (s *HandlerTestSuite) TestGetPlaylistWithoutVideoYet() {
	s.service.EXPECT().Window(gomock.Any(), "a").Return(broadcast.Window{}, broadcast.ErrNotReady)

	rec := s.request(s.handler.GetPlaylist, "")

	s.Equal(http.StatusServiceUnavailable, rec.Code)
}

func (s *HandlerTestSuite) TestGetSegmentSuccessfully() {
	s.service.EXPECT().Segment("a", int64(12)).Return(broadcast.Segment{Data: []byte("video"), ContentType: "video/mp2t"}, nil)

	rec := s.request(s.handler.GetSegment, "12.ts")

	s.Equal(http.StatusOK, rec.Code)
	s.Equal("video/mp2t", rec.Header().Get("Content-Type"))
	s.Equal("video", rec.Body.String())
}

func (s *HandlerTestSuite) TestGetSegmentWithInvalidName() {
	rec := s.request(s.handler.GetSegment, "x.ts")

	s.Equal(http.StatusNotFound, rec.Code)
}
