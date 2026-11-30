package channellist_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodriez/RodriTV/internal/channellist"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type HandlerTestSuite struct {
	suite.Suite
	service *MockChannelListServiceGateway
	handler channellist.Handler
}

func TestHandler(t *testing.T) {
	suite.Run(t, new(HandlerTestSuite))
}

func (s *HandlerTestSuite) SetupTest() {
	s.service = NewMockChannelListServiceGateway(gomock.NewController(s.T()))
	s.handler = channellist.NewHandler(s.service)
}

func (s *HandlerTestSuite) getList() *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "http://192.168.0.10:9291/channels.m3u", nil)
	rec := httptest.NewRecorder()

	s.handler.GetList(rec, req)

	return rec
}

func (s *HandlerTestSuite) TestGetListSuccessfully() {
	s.service.EXPECT().ListChannels().Return([]channellist.Channel{
		{ID: "a", Name: "Noticias", Logo: "https://example.com/logo.png"},
		{ID: "b", Name: "Cine"},
	}, nil)

	rec := s.getList()

	s.Equal(http.StatusOK, rec.Code)
	s.Equal("audio/x-mpegurl; charset=utf-8", rec.Header().Get("Content-Type"))
	s.Equal("#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"a\" tvg-logo=\"https://example.com/logo.png\",Noticias\n"+
		"http://192.168.0.10:9291/channels/a/index.m3u8\n"+
		"#EXTINF:-1 tvg-id=\"b\",Cine\n"+
		"http://192.168.0.10:9291/channels/b/index.m3u8\n", rec.Body.String())
}

func (s *HandlerTestSuite) TestGetListWithCharactersThatBreakAnEntry() {
	s.service.EXPECT().ListChannels().Return([]channellist.Channel{
		{ID: "a", Name: "Uno\r\nhttp://other", Logo: "x\" y=\"z"},
	}, nil)

	rec := s.getList()

	s.Equal("#EXTM3U\n"+
		"#EXTINF:-1 tvg-id=\"a\" tvg-logo=\"x y=z\",Unohttp://other\n"+
		"http://192.168.0.10:9291/channels/a/index.m3u8\n", rec.Body.String())
}

func (s *HandlerTestSuite) TestGetListWithoutAvailableList() {
	s.service.EXPECT().ListChannels().Return(nil, channellist.ErrListNotAvailable)

	rec := s.getList()

	s.Equal(http.StatusNotFound, rec.Code)
	s.JSONEq(`{"title":"Not Found","detail":"Resource not exist","errors":["channel list not available"]}`, rec.Body.String())
}

func (s *HandlerTestSuite) reload() *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "http://192.168.0.10:9291/channels/reload", nil)
	rec := httptest.NewRecorder()

	s.handler.Reload(rec, req)

	return rec
}

func (s *HandlerTestSuite) TestReloadSuccessfully() {
	s.service.EXPECT().Load(gomock.Any()).Return(nil)

	rec := s.reload()

	s.Equal(http.StatusOK, rec.Code)
	s.Equal("application/json", rec.Header().Get("Content-Type"))
	s.JSONEq(`{"updated":true}`, rec.Body.String())
}

func (s *HandlerTestSuite) TestReloadWithUnavailableSource() {
	s.service.EXPECT().Load(gomock.Any()).Return(channellist.ErrSourceUnavailable)

	rec := s.reload()

	s.Equal(http.StatusOK, rec.Code)
	s.JSONEq(`{"updated":false}`, rec.Body.String())
}

func (s *HandlerTestSuite) TestReloadWithUnwritableStore() {
	s.service.EXPECT().Load(gomock.Any()).Return(channellist.ErrListNotSaved)

	rec := s.reload()

	s.Equal(http.StatusOK, rec.Code)
	s.JSONEq(`{"updated":false}`, rec.Body.String())
}
