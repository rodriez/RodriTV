package channellist_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rodriez/RodriTV/internal/channellist"
	"github.com/stretchr/testify/suite"
)

type FileStoreTestSuite struct {
	suite.Suite
	path  string
	store channellist.FileChannelStore
}

func TestFileChannelStore(t *testing.T) {
	suite.Run(t, new(FileStoreTestSuite))
}

func (s *FileStoreTestSuite) SetupTest() {
	s.path = filepath.Join(s.T().TempDir(), ".cache", "playlist.json")
	s.store = channellist.NewFileChannelStore(s.path)
}

func (s *FileStoreTestSuite) channels() []channellist.Channel {
	return []channellist.Channel{{
		ID:           "a",
		Name:         "Canal Uno",
		Logo:         "http://logos/uno.png",
		ListPosition: 1,
		Status:       channellist.ChannelStatusActive,
		Signals: []channellist.Signal{{
			URL:                "http://source/uno.m3u8?token=abc",
			Priority:           1,
			NeedBrowser:        true,
			NeedRefresh:        true,
			RefreshRateSeconds: 30,
			BufferEnabled:      true,
			BufferSize:         10,
		}},
	}}
}

func (s *FileStoreTestSuite) TestSaveSuccessfully() {
	err := s.store.Save(s.channels())
	reopened := channellist.NewFileChannelStore(s.path)
	list, readErr := reopened.Read()

	s.Require().NoError(err)
	s.Require().NoError(readErr)
	s.Equal(s.channels(), list)
	info, statErr := os.Stat(s.path)
	s.Require().NoError(statErr)
	s.Equal(os.FileMode(0o600), info.Mode().Perm())
	entries, dirErr := os.ReadDir(filepath.Dir(s.path))
	s.Require().NoError(dirErr)
	s.Len(entries, 1)
}

func (s *FileStoreTestSuite) TestSaveWithoutChannels() {
	err := s.store.Save([]channellist.Channel{})
	list, readErr := s.store.Read()

	s.Require().NoError(err)
	s.NoError(readErr)
	s.Empty(list)
}

func (s *FileStoreTestSuite) TestSaveWithUnwritablePath() {
	s.Require().NoError(os.MkdirAll(s.path, 0o700))

	err := s.store.Save(s.channels())

	s.ErrorIs(err, channellist.ErrListNotSaved)
	entries, dirErr := os.ReadDir(filepath.Dir(s.path))
	s.Require().NoError(dirErr)
	s.Len(entries, 1)
}

func (s *FileStoreTestSuite) TestReadWithoutFile() {
	_, err := s.store.Read()

	s.ErrorIs(err, channellist.ErrListNotAvailable)
}

func (s *FileStoreTestSuite) TestReadWithDamagedFile() {
	s.Require().NoError(os.MkdirAll(filepath.Dir(s.path), 0o700))
	s.Require().NoError(os.WriteFile(s.path, []byte(`[{"id":"a"`), 0o600))

	_, err := s.store.Read()

	s.ErrorIs(err, channellist.ErrListNotAvailable)
}

func (s *FileStoreTestSuite) TestReadWithNullContent() {
	s.Require().NoError(os.MkdirAll(filepath.Dir(s.path), 0o700))
	s.Require().NoError(os.WriteFile(s.path, []byte(`null`), 0o600))

	_, err := s.store.Read()

	s.ErrorIs(err, channellist.ErrListNotAvailable)
}
