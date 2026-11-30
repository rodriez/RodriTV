package channeladmin_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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

func (s *HandlerTestSuite) submit(handle http.HandlerFunc, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("channel_id", "a")
	rec := httptest.NewRecorder()

	handle(rec, req)

	return rec
}

func (s *HandlerTestSuite) channelForm() url.Values {
	return url.Values{
		"name": {" Noticias "}, "logo": {"l.png"}, "listPosition": {"2"}, "status": {"ACTIVE"},
		"signals.0.url": {"u1"}, "signals.0.priority": {"1"}, "signals.0.needBrowser": {"on"},
		"signals.0.needRefresh": {"on"}, "signals.0.refreshRateSeconds": {"30"},
		"signals.0.bufferEnabled": {"on"}, "signals.0.bufferSize": {"10"},
		// Unchecked options drop their numbers
		"signals.1.url": {"u2"}, "signals.1.priority": {"2"}, "signals.1.refreshRateSeconds": {"9"},
	}
}

func (s *HandlerTestSuite) submittedChannel() channeladmin.Channel {
	return channeladmin.Channel{
		Name: "Noticias", Logo: "l.png", ListPosition: 2, Status: channeladmin.ChannelStatusActive,
		Signals: []channeladmin.Signal{
			{URL: "u1", Priority: 1, NeedBrowser: true, NeedRefresh: true, RefreshRateSeconds: 30, BufferEnabled: true, BufferSize: 10},
			{URL: "u2", Priority: 2},
		},
	}
}

func (s *HandlerTestSuite) TestCreateChannelSuccessfully() {
	s.service.EXPECT().CreateChannel(gomock.Any(), s.submittedChannel()).Return(nil)

	rec := s.submit(s.handler.CreateChannel, s.channelForm())

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), `hx-get="/channels"`)
}

func (s *HandlerTestSuite) TestCreateChannelWithInvalidSignal() {
	s.service.EXPECT().CreateChannel(gomock.Any(), gomock.Any()).
		Return(channeladmin.SignalError{Number: 2, Cause: channeladmin.ErrRepeatedPriority})

	rec := s.submit(s.handler.CreateChannel, s.channelForm())

	s.Equal(http.StatusUnprocessableEntity, rec.Code)
	s.Equal("#alerts", rec.Header().Get("HX-Retarget"))
	s.Contains(rec.Body.String(), "Señal 2: otra señal ya usa esa prioridad.")
}

func (s *HandlerTestSuite) TestCreateChannelWithHugeForm() {
	rec := s.submit(s.handler.CreateChannel, url.Values{"name": {strings.Repeat("a", 70<<10)}})

	s.Equal(http.StatusBadRequest, rec.Code)
}

func (s *HandlerTestSuite) TestUpdateChannelSuccessfully() {
	expected := s.submittedChannel()
	expected.ID = "a"
	s.service.EXPECT().UpdateChannel(gomock.Any(), expected).Return(nil)

	rec := s.submit(s.handler.UpdateChannel, s.channelForm())

	s.Equal(http.StatusOK, rec.Code)
}

func (s *HandlerTestSuite) TestUpdateChannelWithInvalidPosition() {
	form := s.channelForm()
	form.Set("listPosition", "")
	expected := s.submittedChannel()
	expected.ID, expected.ListPosition = "a", -1
	s.service.EXPECT().UpdateChannel(gomock.Any(), expected).Return(channeladmin.ErrInvalidListPosition)

	rec := s.submit(s.handler.UpdateChannel, form)

	s.Contains(rec.Body.String(), "La posición debe ser un número")
}

func (s *HandlerTestSuite) TestNewChannelSuccessfully() {
	s.service.EXPECT().NewChannelDraft(gomock.Any()).Return(channeladmin.Channel{
		ListPosition: 4, Signals: []channeladmin.Signal{{Priority: 1}},
	}, nil)

	rec := s.serve(s.handler.NewChannel)

	s.Contains(rec.Body.String(), `hx-post="/channels"`)
	s.Contains(rec.Body.String(), `name="listPosition" value="4"`)
	s.NotContains(rec.Body.String(), `name="status"`)
}

func (s *HandlerTestSuite) TestEditChannelSuccessfully() {
	s.service.EXPECT().GetChannel(gomock.Any(), "a").Return(s.existingChannel(), nil)

	rec := s.serve(s.handler.EditChannel, "channel_id", "a")

	body := rec.Body.String()
	s.Contains(body, `hx-put="/channels/a"`)
	s.Contains(body, `value="https://example.com/live.m3u8?token=secret"`)
	s.Contains(body, `<option value="ACTIVE" selected>`)
	s.Equal("no-store", rec.Header().Get("Cache-Control"))
}

func (s *HandlerTestSuite) TestEditChannelWithMissingChannel() {
	s.service.EXPECT().GetChannel(gomock.Any(), "a").Return(channeladmin.Channel{}, channeladmin.ErrChannelNotFound)

	rec := s.serve(s.handler.EditChannel, "channel_id", "a")

	s.Equal(http.StatusNotFound, rec.Code)
}

func (s *HandlerTestSuite) expectReorderedList() {
	s.service.EXPECT().ListChannels(gomock.Any()).Return([]channeladmin.Channel{s.existingChannel()}, nil)
}

func (s *HandlerTestSuite) TestDeleteChannelSuccessfully() {
	s.service.EXPECT().DeleteChannel(gomock.Any(), "b").Return(nil)
	s.expectReorderedList()

	rec := s.serve(s.handler.DeleteChannel, "channel_id", "b")

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), `class="channels"`)
}

func (s *HandlerTestSuite) TestDeleteChannelWithAPIFailure() {
	s.service.EXPECT().DeleteChannel(gomock.Any(), "b").Return(channeladmin.ErrAPIUnavailable)

	rec := s.serve(s.handler.DeleteChannel, "channel_id", "b")

	s.Equal(http.StatusBadGateway, rec.Code)
	s.Equal("channels-changed", rec.Header().Get("HX-Trigger-After-Settle"))
}

func (s *HandlerTestSuite) TestMoveChannelUpSuccessfully() {
	s.service.EXPECT().MoveChannelUp(gomock.Any(), "b").Return(nil)
	s.expectReorderedList()

	rec := s.serve(s.handler.MoveChannelUp, "channel_id", "b")

	s.Equal(http.StatusOK, rec.Code)
}

func (s *HandlerTestSuite) TestMoveChannelDownWithMissingChannel() {
	s.service.EXPECT().MoveChannelDown(gomock.Any(), "b").Return(channeladmin.ErrChannelNotFound)

	rec := s.serve(s.handler.MoveChannelDown, "channel_id", "b")

	s.Equal(http.StatusNotFound, rec.Code)
}

func (s *HandlerTestSuite) TestReloadListSuccessfully() {
	s.service.EXPECT().ReloadList(gomock.Any()).Return(nil)

	rec := s.serve(s.handler.ReloadList)

	s.Equal(http.StatusOK, rec.Code)
	s.Contains(rec.Body.String(), "Lista actualizada.")
}

func (s *HandlerTestSuite) TestReloadListWithListNotUpdated() {
	s.service.EXPECT().ReloadList(gomock.Any()).Return(channeladmin.ErrListNotReloaded)

	rec := s.serve(s.handler.ReloadList)

	s.Equal(http.StatusBadGateway, rec.Code)
	s.Equal("#alerts", rec.Header().Get("HX-Retarget"))
	s.Contains(rec.Body.String(), "No se pudo actualizar; se conserva la anterior.")
}

func (s *HandlerTestSuite) TestReloadListWithUnavailableCore() {
	s.service.EXPECT().ReloadList(gomock.Any()).Return(channeladmin.ErrCoreUnavailable)

	rec := s.serve(s.handler.ReloadList)

	s.Equal(http.StatusBadGateway, rec.Code)
	s.Contains(rec.Body.String(), "No se pudo hablar con RodriTV Core.")
}
