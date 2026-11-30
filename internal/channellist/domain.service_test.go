package channellist_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rodriez/RodriTV/internal/channellist"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

type ServiceTestSuite struct {
	suite.Suite
	source  *MockChannelSourceGateway
	store   *MockChannelStoreGateway
	service channellist.Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(ServiceTestSuite))
}

func (s *ServiceTestSuite) SetupTest() {
	ctrl := gomock.NewController(s.T())
	s.source = NewMockChannelSourceGateway(ctrl)
	s.store = NewMockChannelStoreGateway(ctrl)
	s.service = channellist.NewService(s.source, s.store)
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
	s.store.EXPECT().Save([]channellist.Channel{first, second}).Return(nil)

	err := s.service.Load(context.Background())

	s.NoError(err)
}

func (s *ServiceTestSuite) TestLoadWithUnavailableSource() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return(nil, channellist.ErrSourceUnavailable)

	err := s.service.Load(context.Background())

	// The store mock fails the test if the list is saved.
	s.ErrorIs(err, channellist.ErrSourceUnavailable)
}

func (s *ServiceTestSuite) TestLoadWithoutChannels() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{}, nil)
	s.store.EXPECT().Save([]channellist.Channel{}).Return(nil)

	err := s.service.Load(context.Background())

	s.NoError(err)
}

func (s *ServiceTestSuite) TestLoadWithUnwritableStore() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{}, nil)
	s.store.EXPECT().Save(gomock.Any()).Return(channellist.ErrListNotSaved)

	err := s.service.Load(context.Background())

	s.ErrorIs(err, channellist.ErrListNotSaved)
}

func (s *ServiceTestSuite) TestListChannelsSuccessfully() {
	stored := []channellist.Channel{s.channel("a", 1, channellist.ChannelStatusActive)}
	s.store.EXPECT().Read().Return(stored, nil)

	list, err := s.service.ListChannels()

	s.NoError(err)
	s.Equal(stored, list)
}

func (s *ServiceTestSuite) TestGetChannelSuccessfully() {
	active := s.channel("a", 1, channellist.ChannelStatusActive)
	s.store.EXPECT().Read().Return([]channellist.Channel{active}, nil)

	found, err := s.service.GetChannel("a")

	s.NoError(err)
	s.Equal(active, found)
}

func (s *ServiceTestSuite) TestGetChannelWithUnknownID() {
	s.store.EXPECT().Read().Return([]channellist.Channel{}, nil)

	_, err := s.service.GetChannel("p")

	s.ErrorIs(err, channellist.ErrChannelNotFound)
}

func (s *ServiceTestSuite) TestGetChannelWithoutList() {
	s.store.EXPECT().Read().Return(nil, channellist.ErrListNotAvailable)

	_, err := s.service.GetChannel("a")

	s.ErrorIs(err, channellist.ErrChannelNotFound)
}

func (s *ServiceTestSuite) TestLoadWithRetrySucceedsAfterFailures() {
	gomock.InOrder(
		s.source.EXPECT().ListChannels(gomock.Any()).Return(nil, channellist.ErrSourceUnavailable).Times(4),
		s.source.EXPECT().ListChannels(gomock.Any()).Return([]channellist.Channel{}, nil),
	)
	s.store.EXPECT().Save(gomock.Any()).Return(nil)

	err := s.service.LoadWithRetry(context.Background(), 5, time.Millisecond)

	s.NoError(err)
}

func (s *ServiceTestSuite) TestLoadWithRetryGivesUp() {
	s.source.EXPECT().ListChannels(gomock.Any()).Return(nil, channellist.ErrSourceUnavailable).Times(5)

	err := s.service.LoadWithRetry(context.Background(), 5, time.Millisecond)

	s.ErrorIs(err, channellist.ErrSourceUnavailable)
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

func (s *ServiceTestSuite) TestLoadWithAnotherLoadRunning() {
	var running, overlapped atomic.Int32
	s.source.EXPECT().ListChannels(gomock.Any()).DoAndReturn(func(context.Context) ([]channellist.Channel, error) {
		if running.Add(1) > 1 {
			overlapped.Add(1)
		}
		time.Sleep(10 * time.Millisecond)
		return []channellist.Channel{}, nil
	}).Times(5)
	s.store.EXPECT().Save(gomock.Any()).DoAndReturn(func([]channellist.Channel) error {
		running.Add(-1)
		return nil
	}).Times(5)

	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			s.NoError(s.service.Load(context.Background()))
		})
	}
	wg.Wait()

	s.Zero(overlapped.Load())
}
