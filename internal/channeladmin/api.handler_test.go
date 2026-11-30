package channeladmin_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodriez/RodriTV/internal/channeladmin"
	"github.com/rodriez/RodriTV/web"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type HandlerTestSuite struct {
	suite.Suite
	service *MockChannelServiceGateway
	handler channeladmin.Handler
}

func TestHandler(t *testing.T) {
	suite.Run(t, new(HandlerTestSuite))
}

func (s *HandlerTestSuite) SetupTest() {
	s.service = NewMockChannelServiceGateway(gomock.NewController(s.T()))
	s.handler = channeladmin.NewHandler(s.service, web.Files)
}

func (s *HandlerTestSuite) serve(handle http.HandlerFunc, values ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if len(values) == 2 {
		req.SetPathValue(values[0], values[1])
	}
	rec := httptest.NewRecorder()

	handle(rec, req)

	return rec
}

func (s *HandlerTestSuite) existingChannel() channeladmin.Channel {
	return channeladmin.Channel{
		ID: "a", Name: "<b>Noticias</b>", Logo: "https://example.com/logo.png", ListPosition: 2,
		Status:  channeladmin.ChannelStatusActive,
		Signals: []channeladmin.Signal{{URL: "https://example.com/live.m3u8?token=secret", Priority: 1}},
	}
}

func (s *HandlerTestSuite) TestListChannelsSuccessfully() {
	s.service.EXPECT().ListChannels(gomock.Any()).Return([]channeladmin.Channel{s.existingChannel()}, nil)

	rec := s.serve(s.handler.ListChannels)

	body := rec.Body.String()
	s.Equal(http.StatusOK, rec.Code)
	s.Contains(body, "&lt;b&gt;Noticias&lt;/b&gt;")
	s.Contains(body, `src="https://example.com/logo.png"`)
	s.Contains(body, ">2</span>")
	s.Contains(body, "Activo")
	s.Contains(body, `hx-post="/channels/a/pause"`)
	s.NotContains(body, "secret")
}

func (s *HandlerTestSuite) TestListChannelsWithoutLogo() {
	channel := s.existingChannel()
	channel.Logo = ""
	s.service.EXPECT().ListChannels(gomock.Any()).Return([]channeladmin.Channel{channel}, nil)

	rec := s.serve(s.handler.ListChannels)

	s.NotContains(rec.Body.String(), "<img")
}

func (s *HandlerTestSuite) TestListChannelsWithoutChannels() {
	s.service.EXPECT().ListChannels(gomock.Any()).Return(nil, nil)

	rec := s.serve(s.handler.ListChannels)

	s.Contains(rec.Body.String(), "Todavía no hay canales.")
}

func (s *HandlerTestSuite) TestListChannelsWithAPIFailure() {
	s.service.EXPECT().ListChannels(gomock.Any()).Return(nil, channeladmin.ErrAPIUnavailable)

	rec := s.serve(s.handler.ListChannels)

	s.Equal(http.StatusBadGateway, rec.Code)
	s.Equal("#alerts", rec.Header().Get("HX-Retarget"))
	s.Contains(rec.Body.String(), "RodriTV API")
}

func (s *HandlerTestSuite) TestActivateChannelSuccessfully() {
	s.service.EXPECT().ActivateChannel(gomock.Any(), "a").Return(s.existingChannel(), nil)

	rec := s.serve(s.handler.ActivateChannel, "channel_id", "a")

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), "Pausar")
}

func (s *HandlerTestSuite) TestActivateChannelWithMissingChannel() {
	s.service.EXPECT().ActivateChannel(gomock.Any(), "a").Return(channeladmin.Channel{}, channeladmin.ErrChannelNotFound)

	rec := s.serve(s.handler.ActivateChannel, "channel_id", "a")

	s.Equal(http.StatusNotFound, rec.Code)
}

func (s *HandlerTestSuite) TestPauseChannelSuccessfully() {
	channel := s.existingChannel()
	channel.Status = channeladmin.ChannelStatusPaused
	s.service.EXPECT().PauseChannel(gomock.Any(), "a").Return(channel, nil)

	rec := s.serve(s.handler.PauseChannel, "channel_id", "a")

	s.Contains(rec.Body.String(), "Pausado")
	s.Contains(rec.Body.String(), `hx-post="/channels/a/activate"`)
}

func (s *HandlerTestSuite) TestPauseChannelWithAPIFailure() {
	s.service.EXPECT().PauseChannel(gomock.Any(), "a").Return(channeladmin.Channel{}, channeladmin.ErrAPIUnavailable)

	rec := s.serve(s.handler.PauseChannel, "channel_id", "a")

	s.Equal(http.StatusBadGateway, rec.Code)
}

func (s *HandlerTestSuite) TestGetPageSuccessfully() {
	rec := s.serve(s.handler.GetPage)

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), "/static/htmx.min.js")
}

func (s *HandlerTestSuite) TestGetAssetSuccessfully() {
	rec := s.serve(s.handler.GetAsset, "file", "htmx.min.js")

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Header().Get("Content-Type"), "javascript")
}

func (s *HandlerTestSuite) TestGetAssetWithUnknownFile() {
	rec := s.serve(s.handler.GetAsset, "file", "missing.js")

	s.Equal(http.StatusNotFound, rec.Code)
}

func (s *HandlerTestSuite) TestForbiddenOrigin() {
	rec := s.serve(s.handler.ForbiddenOrigin)

	s.Equal(http.StatusForbidden, rec.Code)
	s.Contains(rec.Body.String(), "otro origen")
}
