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
	core    *MockCoreGateway
	service channeladmin.Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(ServiceTestSuite))
}

func (s *ServiceTestSuite) SetupTest() {
	ctrl := gomock.NewController(s.T())
	s.api = NewMockChannelAPIGateway(ctrl)
	s.core = NewMockCoreGateway(ctrl)
	s.service = channeladmin.NewService(s.api, s.core)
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

func (s *ServiceTestSuite) newChannel() channeladmin.Channel {
	return channeladmin.Channel{
		Name: "Deportes", ListPosition: 3, Status: channeladmin.ChannelStatusPaused,
		Signals: []channeladmin.Signal{{URL: "https://example.com/live.m3u8", Priority: 1}},
	}
}

func (s *ServiceTestSuite) expectRegistered() {
	s.api.EXPECT().List(gomock.Any()).Return([]channeladmin.Channel{
		s.existingChannel(channeladmin.ChannelStatusActive),
		{ID: "gone", ListPosition: 3, Status: channeladmin.ChannelStatusDeleted},
	}, nil)
}

func (s *ServiceTestSuite) createInvalid(change func(*channeladmin.Channel)) error {
	candidate := s.newChannel()
	change(&candidate)
	s.expectRegistered()

	return s.service.CreateChannel(context.Background(), candidate)
}

func (s *ServiceTestSuite) TestCreateChannelSuccessfully() {
	expected := s.newChannel()
	candidate := s.newChannel()
	candidate.ID, candidate.Status = "chosen", channeladmin.ChannelStatusActive
	s.expectRegistered()
	s.api.EXPECT().Create(gomock.Any(), &expected).Return(nil)

	s.NoError(s.service.CreateChannel(context.Background(), candidate))
}

func (s *ServiceTestSuite) TestCreateChannelWithoutName() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.Name = "" })

	s.ErrorIs(err, channeladmin.ErrInvalidName)
}

func (s *ServiceTestSuite) TestCreateChannelWithNegativePosition() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.ListPosition = -1 })

	s.ErrorIs(err, channeladmin.ErrInvalidListPosition)
}

func (s *ServiceTestSuite) TestCreateChannelWithRepeatedPosition() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.ListPosition = 2 })

	s.ErrorIs(err, channeladmin.ErrRepeatedListPosition)
}

func (s *ServiceTestSuite) TestCreateChannelWithoutSignals() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.Signals = nil })

	s.ErrorIs(err, channeladmin.ErrEmptySignals)
}

func (s *ServiceTestSuite) TestCreateChannelWithTooManySignals() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.Signals = make([]channeladmin.Signal, 6) })

	s.ErrorIs(err, channeladmin.ErrTooManySignals)
}

func (s *ServiceTestSuite) TestCreateChannelWithoutSignalURL() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.Signals[0].URL = "" })

	s.ErrorIs(err, channeladmin.ErrInvalidSignalURL)
}

func (s *ServiceTestSuite) TestCreateChannelWithInvalidPriority() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.Signals[0].Priority = 0 })

	s.ErrorIs(err, channeladmin.ErrInvalidSignalPriority)
}

func (s *ServiceTestSuite) TestCreateChannelWithRepeatedPriority() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.Signals = append(c.Signals, c.Signals[0]) })

	s.Equal(channeladmin.SignalError{Number: 2, Cause: channeladmin.ErrRepeatedPriority}, err)
}

func (s *ServiceTestSuite) TestCreateChannelWithShortRefresh() {
	err := s.createInvalid(func(c *channeladmin.Channel) {
		c.Signals[0].NeedRefresh, c.Signals[0].RefreshRateSeconds = true, 4
	})

	s.ErrorIs(err, channeladmin.ErrInvalidRefreshRate)
}

func (s *ServiceTestSuite) TestCreateChannelWithEmptyBuffer() {
	err := s.createInvalid(func(c *channeladmin.Channel) { c.Signals[0].BufferEnabled = true })

	s.ErrorIs(err, channeladmin.ErrInvalidBufferSize)
}

func (s *ServiceTestSuite) TestUpdateChannelKeepingItsPosition() {
	candidate := s.existingChannel(channeladmin.ChannelStatusPaused)
	s.api.EXPECT().Get(gomock.Any(), "a").Return(s.existingChannel(channeladmin.ChannelStatusActive), nil)
	s.expectRegistered()
	s.api.EXPECT().Replace(gomock.Any(), &candidate).Return(nil)

	s.NoError(s.service.UpdateChannel(context.Background(), candidate))
}

func (s *ServiceTestSuite) TestUpdateChannelWithDeletedStatus() {
	s.api.EXPECT().Get(gomock.Any(), "a").Return(s.existingChannel(channeladmin.ChannelStatusActive), nil)
	s.expectRegistered()

	err := s.service.UpdateChannel(context.Background(), s.existingChannel(channeladmin.ChannelStatusDeleted))

	s.ErrorIs(err, channeladmin.ErrInvalidStatus)
}

func (s *ServiceTestSuite) TestUpdateChannelWithMissingChannel() {
	s.api.EXPECT().Get(gomock.Any(), "a").Return(channeladmin.Channel{}, nil)

	err := s.service.UpdateChannel(context.Background(), s.existingChannel(channeladmin.ChannelStatusActive))

	s.ErrorIs(err, channeladmin.ErrChannelNotFound)
}

func (s *ServiceTestSuite) TestNewChannelDraftTakesNextPosition() {
	s.expectRegistered()

	draft, err := s.service.NewChannelDraft(context.Background())

	s.Require().NoError(err)
	s.Equal(3, draft.ListPosition)
	s.Equal([]channeladmin.Signal{{Priority: 1}}, draft.Signals)
}

func (s *ServiceTestSuite) channelAt(id string, position int) channeladmin.Channel {
	channel := s.existingChannel(channeladmin.ChannelStatusActive)
	channel.ID, channel.ListPosition = id, position

	return channel
}

func (s *ServiceTestSuite) expectList(channels ...channeladmin.Channel) {
	s.api.EXPECT().List(gomock.Any()).Return(channels, nil)
}

func (s *ServiceTestSuite) expectReplace(channel channeladmin.Channel, err error) *gomock.Call {
	return s.api.EXPECT().Replace(gomock.Any(), &channel).Return(err)
}

func (s *ServiceTestSuite) TestDeleteChannelSuccessfully() {
	s.expectList(s.channelAt("a", 1), s.channelAt("b", 2), s.channelAt("c", 3), s.channelAt("d", 4))
	deleted := s.channelAt("b", 2)
	deleted.Status = channeladmin.ChannelStatusDeleted
	gomock.InOrder(
		s.expectReplace(deleted, nil),
		s.expectReplace(s.channelAt("c", 2), nil),
		s.expectReplace(s.channelAt("d", 3), nil),
	)

	s.NoError(s.service.DeleteChannel(context.Background(), "b"))
}

func (s *ServiceTestSuite) TestDeleteChannelWithMissingChannel() {
	s.expectList(s.channelAt("a", 1))

	err := s.service.DeleteChannel(context.Background(), "b")

	s.ErrorIs(err, channeladmin.ErrChannelNotFound)
}

func (s *ServiceTestSuite) TestDeleteChannelWithDeletionFailure() {
	s.expectList(s.channelAt("a", 1), s.channelAt("b", 2))
	s.api.EXPECT().Replace(gomock.Any(), gomock.Any()).Return(channeladmin.ErrAPIUnavailable)

	err := s.service.DeleteChannel(context.Background(), "a")

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
}

func (s *ServiceTestSuite) TestMoveChannelUpSuccessfully() {
	s.expectList(s.channelAt("a", 1), s.channelAt("b", 2), s.channelAt("c", 3))
	gomock.InOrder(
		s.expectReplace(s.channelAt("b", 1), nil),
		s.expectReplace(s.channelAt("a", 2), nil),
	)

	s.NoError(s.service.MoveChannelUp(context.Background(), "b"))
}

func (s *ServiceTestSuite) TestMoveChannelDownRepairsGapsAndRepeated() {
	s.expectList(s.channelAt("a", 2), s.channelAt("b", 2), s.channelAt("c", 7))
	gomock.InOrder(
		s.expectReplace(s.channelAt("b", 1), nil),
		s.expectReplace(s.channelAt("c", 3), nil),
	)

	s.NoError(s.service.MoveChannelDown(context.Background(), "a"))
}

func (s *ServiceTestSuite) TestMoveChannelUpAtTheTop() {
	s.expectList(s.channelAt("a", 1), s.channelAt("b", 2))

	s.NoError(s.service.MoveChannelUp(context.Background(), "a"))
}

func (s *ServiceTestSuite) TestMoveChannelStopsAtTheFirstFailure() {
	s.expectList(s.channelAt("a", 1), s.channelAt("b", 2))
	s.expectReplace(s.channelAt("b", 1), channeladmin.ErrAPIUnavailable)

	err := s.service.MoveChannelUp(context.Background(), "b")

	s.ErrorIs(err, channeladmin.ErrAPIUnavailable)
}

func (s *ServiceTestSuite) TestReloadListSuccessfully() {
	s.core.EXPECT().Reload(gomock.Any()).Return(nil)

	err := s.service.ReloadList(context.Background())

	s.NoError(err)
}

func (s *ServiceTestSuite) TestReloadListWithListNotUpdated() {
	s.core.EXPECT().Reload(gomock.Any()).Return(channeladmin.ErrListNotReloaded)

	err := s.service.ReloadList(context.Background())

	s.ErrorIs(err, channeladmin.ErrListNotReloaded)
}
