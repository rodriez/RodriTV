package channeladmin_test

import (
	"context"
	"testing"

	"github.com/rodriez/RodriTV/internal/channeladmin"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type ServiceTestSuite struct {
	suite.Suite
	api     *MockChannelAPIGateway
	service channeladmin.Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(ServiceTestSuite))
}

func (s *ServiceTestSuite) SetupTest() {
	s.api = NewMockChannelAPIGateway(gomock.NewController(s.T()))
	s.service = channeladmin.NewService(s.api)
}

func (s *ServiceTestSuite) existingChannel(status channeladmin.ChannelStatus) channeladmin.Channel {
	return channeladmin.Channel{
		ID: "a", Name: "Noticias", Logo: "https://example.com/logo.png", ListPosition: 2, Status: status,
		Signals: []channeladmin.Signal{{URL: "https://example.com/live.m3u8", Priority: 1, BufferEnabled: true, BufferSize: 10}},
	}
}

func (s *ServiceTestSuite) TestListChannelsSuccessfully() {
	s.api.EXPECT().List(gomock.Any()).Return([]channeladmin.Channel{
		{ID: "c", ListPosition: 3, Status: channeladmin.ChannelStatusPaused},
		{ID: "d", ListPosition: 1, Status: channeladmin.ChannelStatusDeleted},
		{ID: "a", ListPosition: 1, Status: channeladmin.ChannelStatusActive},
	}, nil)

	list, err := s.service.ListChannels(context.Background())

	s.Require().NoError(err)
	s.Equal([]channeladmin.Channel{
		{ID: "a", ListPosition: 1, Status: channeladmin.ChannelStatusActive},
		{ID: "c", ListPosition: 3, Status: channeladmin.ChannelStatusPaused},
	}, list)
}

func (s *ServiceTestSuite) TestListChannelsWithAPIFailure() {
	s.api.EXPECT().List(gomock.Any()).Return(nil, channeladmin.ErrAPIUnavailable)

	_, err := s.service.ListChannels(context.Background())

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
}

func (s *ServiceTestSuite) TestActivateChannelSuccessfully() {
	expected := s.existingChannel(channeladmin.ChannelStatusActive)
	s.api.EXPECT().Get(gomock.Any(), "a").Return(s.existingChannel(channeladmin.ChannelStatusPaused), nil)
	s.api.EXPECT().Replace(gomock.Any(), &expected).Return(nil)

	channel, err := s.service.ActivateChannel(context.Background(), "a")

	s.Require().NoError(err)
	s.Equal(s.existingChannel(channeladmin.ChannelStatusActive), channel)
}

func (s *ServiceTestSuite) TestPauseChannelSuccessfully() {
	expected := s.existingChannel(channeladmin.ChannelStatusPaused)
	s.api.EXPECT().Get(gomock.Any(), "a").Return(s.existingChannel(channeladmin.ChannelStatusActive), nil)
	s.api.EXPECT().Replace(gomock.Any(), &expected).Return(nil)

	channel, err := s.service.PauseChannel(context.Background(), "a")

	s.Require().NoError(err)
	s.Equal(expected, channel)
}

func (s *ServiceTestSuite) TestActivateChannelWithMissingChannel() {
	s.api.EXPECT().Get(gomock.Any(), "a").Return(channeladmin.Channel{}, nil)

	_, err := s.service.ActivateChannel(context.Background(), "a")

	s.ErrorIs(err, channeladmin.ErrChannelNotFound)
}

func (s *ServiceTestSuite) TestActivateChannelWithDeletedChannel() {
	s.api.EXPECT().Get(gomock.Any(), "a").Return(s.existingChannel(channeladmin.ChannelStatusDeleted), nil)

	_, err := s.service.ActivateChannel(context.Background(), "a")

	s.ErrorIs(err, channeladmin.ErrChannelNotFound)
}

func (s *ServiceTestSuite) TestPauseChannelWithReadFailure() {
	s.api.EXPECT().Get(gomock.Any(), "a").Return(channeladmin.Channel{}, channeladmin.ErrAPIUnavailable)

	_, err := s.service.PauseChannel(context.Background(), "a")

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
}

func (s *ServiceTestSuite) TestPauseChannelWithReplaceFailure() {
	s.api.EXPECT().Get(gomock.Any(), "a").Return(s.existingChannel(channeladmin.ChannelStatusActive), nil)
	s.api.EXPECT().Replace(gomock.Any(), gomock.Any()).Return(channeladmin.ErrAPIUnavailable)

	channel, err := s.service.PauseChannel(context.Background(), "a")

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
	s.Equal(channeladmin.Channel{}, channel)
}
