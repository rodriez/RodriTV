package channeladmin_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodriez/RodriTV/internal/channeladmin"
	"github.com/stretchr/testify/suite"
)

const channelJSON = `{"id":"a","name":"Noticias","logo":"l.png","listPosition":2,"status":"ACTIVE","signals":[{"url":"u","priority":1,"needBrowser":true,"needRefresh":true,"refreshRateSeconds":30,"bufferEnabled":true,"bufferSize":10}]}`

type APIClientTestSuite struct {
	suite.Suite
	method, path, sent string
}

func TestAPIClient(t *testing.T) {
	suite.Run(t, new(APIClientTestSuite))
}

func (s *APIClientTestSuite) clientFor(status int, body string) channeladmin.APIClient {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent, _ := io.ReadAll(r.Body)
		s.method, s.path, s.sent = r.Method, r.URL.Path, string(sent)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	s.T().Cleanup(server.Close)

	return channeladmin.NewAPIClient(server.URL+"/", server.Client())
}

func (s *APIClientTestSuite) existingChannel() channeladmin.Channel {
	return channeladmin.Channel{
		ID: "a", Name: "Noticias", Logo: "l.png", ListPosition: 2, Status: channeladmin.ChannelStatusActive,
		Signals: []channeladmin.Signal{{
			URL: "u", Priority: 1, NeedBrowser: true, NeedRefresh: true,
			RefreshRateSeconds: 30, BufferEnabled: true, BufferSize: 10,
		}},
	}
}

func (s *APIClientTestSuite) TestListSuccessfully() {
	client := s.clientFor(http.StatusOK, "["+channelJSON+"]")

	list, err := client.List(context.Background())

	s.Require().NoError(err)
	s.Equal("/api/v1/channels", s.path)
	s.Equal([]channeladmin.Channel{s.existingChannel()}, list)
}

func (s *APIClientTestSuite) TestListWithNotFound() {
	client := s.clientFor(http.StatusNotFound, "")

	_, err := client.List(context.Background())

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
}

func (s *APIClientTestSuite) TestListWithInvalidJson() {
	client := s.clientFor(http.StatusOK, "{")

	_, err := client.List(context.Background())

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
}

func (s *APIClientTestSuite) TestGetWithMissingChannel() {
	client := s.clientFor(http.StatusNotFound, "")

	channel, err := client.Get(context.Background(), "a")

	s.NoError(err)
	s.Equal(channeladmin.Channel{}, channel)
}

func (s *APIClientTestSuite) TestGetWithServerError() {
	client := s.clientFor(http.StatusInternalServerError, "")

	_, err := client.Get(context.Background(), "a")

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
}

func (s *APIClientTestSuite) TestReplaceSendsEveryAttribute() {
	client := s.clientFor(http.StatusOK, channelJSON)
	candidate := s.existingChannel()

	err := client.Replace(context.Background(), &candidate)

	s.Require().NoError(err)
	s.Equal(http.MethodPut, s.method)
	s.Equal("/api/v1/channels/a", s.path)
	s.JSONEq(channelJSON, s.sent)
}

func (s *APIClientTestSuite) TestReplaceWithMissingChannel() {
	client := s.clientFor(http.StatusNotFound, "")
	candidate := s.existingChannel()

	err := client.Replace(context.Background(), &candidate)

	s.ErrorIs(err, channeladmin.ErrChannelNotFound)
}

func (s *APIClientTestSuite) TestCreateSuccessfully() {
	client := s.clientFor(http.StatusCreated, channelJSON)
	candidate := s.existingChannel()

	err := client.Create(context.Background(), &candidate)

	s.Require().NoError(err)
	s.Equal(http.MethodPost, s.method)
	s.Equal("/api/v1/channels", s.path)
	s.JSONEq(channelJSON, s.sent)
}

func (s *APIClientTestSuite) TestCreateWithRejectedData() {
	client := s.clientFor(http.StatusBadRequest, "")
	candidate := s.existingChannel()

	err := client.Create(context.Background(), &candidate)

	s.ErrorIs(err, channeladmin.ErrRejectedByAPI)
}
