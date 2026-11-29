package channellist_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/rodriez/RodriTV/internal/channellist"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type ServiceTestSuite struct {
	suite.Suite
	source  *MockChannelSourceGateway
	service channellist.Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(ServiceTestSuite))
}

func (s *ServiceTestSuite) SetupTest() {
	s.source = NewMockChannelSourceGateway(gomock.NewController(s.T()))
	s.service = channellist.NewService(s.source)
}

func (s *ServiceTestSuite) channel(id string, position int, status channellist.ChannelStatus) channellist.Channel {
	return channellist.Channel{ID: id, Name: "Canal " + id, ListPosition: position, Status: status}
}

func (s *ServiceTestSuite) TestLoadKeepsOnlyActiveChannelsOrderedByPosition() {
	second := s.channel("b", 2, channellist.ChannelStatusActive)
	first := s.channel("a", 1, channellist.ChannelStatusActive)
	s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{
		second,
		s.channel("paused", 0, "PAUSED"),
		s.channel("deleted", 0, "DELETED"),
		first,
	}, nil)

	err := s.service.Load(context.Background())
	list, listErr := s.service.ListChannels()

	s.Require().NoError(err)
	s.Require().NoError(listErr)
	s.Equal([]channellist.Channel{first, second}, list)
}

func (s *ServiceTestSuite) TestLoadWithUnavailableSource() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return(nil, channellist.ErrSourceUnavailable)

	err := s.service.Load(context.Background())
	_, listErr := s.service.ListChannels()

	s.ErrorIs(err, channellist.ErrSourceUnavailable)
	s.ErrorIs(listErr, channellist.ErrListNotAvailable)
}

func (s *ServiceTestSuite) TestLoadWithoutChannels() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{}, nil)

	err := s.service.Load(context.Background())
	list, listErr := s.service.ListChannels()

	s.Require().NoError(err)
	s.Require().NoError(listErr)
	s.Empty(list)
}

func (s *ServiceTestSuite) TestGetChannel() {
	active := s.channel("a", 1, channellist.ChannelStatusActive)
	s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{active, s.channel("p", 2, "PAUSED")}, nil)
	s.Require().NoError(s.service.Load(context.Background()))

	found, err := s.service.GetChannel("a")
	_, pausedErr := s.service.GetChannel("p")

	s.NoError(err)
	s.Equal(active, found)
	s.ErrorIs(pausedErr, channellist.ErrChannelNotFound)
}

func (s *ServiceTestSuite) TestLoadWithRetrySucceedsAfterFailures() {
	gomock.InOrder(
		s.source.EXPECT().ListChannels(gomock.Any()).Return(nil, channellist.ErrSourceUnavailable).Times(4),
		s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{}, nil),
	)

	err := s.service.LoadWithRetry(context.Background(), 5, time.Millisecond)
	_, listErr := s.service.ListChannels()

	s.NoError(err)
	s.NoError(listErr)
}

func (s *ServiceTestSuite) TestLoadWithRetryGivesUp() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return(nil, channellist.ErrSourceUnavailable).Times(5)

	err := s.service.LoadWithRetry(context.Background(), 5, time.Millisecond)
	_, listErr := s.service.ListChannels()

	s.ErrorIs(err, channellist.ErrSourceUnavailable)
	s.ErrorIs(listErr, channellist.ErrListNotAvailable)
}

func (s *ServiceTestSuite) TestLoadWithRetryCanceledWhileWaiting() {
	ctx, cancel := context.WithCancel(context.Background())
	s.source.EXPECT().ListChannels(gomock.Any()).DoAndReturn(
		func(context.Context) ([]channellist.Channel, error) {
			cancel()
			return nil, channellist.ErrSourceUnavailable
		})

	err := s.service.LoadWithRetry(ctx, 5, time.Hour)

	s.ErrorIs(err, context.Canceled)
}

func (s *ServiceTestSuite) TestQueriesWhileLoading() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{s.channel("a", 1, channellist.ChannelStatusActive)}, nil)

	var wg sync.WaitGroup
	wg.Go(func() { s.NoError(s.service.Load(context.Background())) })
	wg.Go(func() { _, _ = s.service.ListChannels() })
	wg.Go(func() { _, _ = s.service.GetChannel("a") })
	wg.Wait()

	list, err := s.service.ListChannels()
	s.NoError(err)
	s.Len(list, 1)
}
