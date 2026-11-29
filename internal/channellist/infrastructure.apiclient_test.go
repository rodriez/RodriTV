package channellist_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodriez/RodriTV/internal/channellist"
	"github.com/stretchr/testify/suite"
)

type APIChannelSourceTestSuite struct {
	suite.Suite
}

func TestAPIChannelSource(t *testing.T) {
	suite.Run(t, new(APIChannelSourceTestSuite))
}

func (s *APIChannelSourceTestSuite) listFrom(status int, body string) ([]channellist.Channel, error) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Equal("/api/v1/channels", r.URL.Path)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	source := channellist.NewAPIChannelSource(server.URL+"/", server.Client())

	return source.ListChannels(context.Background())
}

func (s *APIChannelSourceTestSuite) TestListChannelsSuccessfully() {
	channels, err := s.listFrom(http.StatusOK,
		`[{"id":"a","name":"Noticias","logo":"l.png","listPosition":2,"status":"ACTIVE","signals":[{"url":"u","priority":1}]}]`)

	s.Require().NoError(err)
	s.Equal([]channellist.Channel{
		{ID: "a", Name: "Noticias", Logo: "l.png", ListPosition: 2, Status: channellist.ChannelStatusActive,
			Signals: []channellist.Signal{{URL: "u", Priority: 1}}},
	}, channels)
}

func (s *APIChannelSourceTestSuite) TestListChannelsWithErrorStatus() {
	channels, err := s.listFrom(http.StatusInternalServerError, `[]`)

	s.ErrorIs(err, channellist.ErrSourceUnavailable)
	s.Nil(channels)
}

func (s *APIChannelSourceTestSuite) TestListChannelsWithInvalidJson() {
	channels, err := s.listFrom(http.StatusOK, `{`)

	s.ErrorIs(err, channellist.ErrSourceUnavailable)
	s.Nil(channels)
}

func (s *APIChannelSourceTestSuite) TestListChannelsWithUnreachableAPI() {
	source := channellist.NewAPIChannelSource("http://127.0.0.1:0", http.DefaultClient)

	channels, err := source.ListChannels(context.Background())

	s.ErrorIs(err, channellist.ErrSourceUnavailable)
	s.Nil(channels)
}
