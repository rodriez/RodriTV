package broadcast_test

import (
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	"github.com/rodriez/RodriTV/internal/broadcast"
	"github.com/rodriez/RodriTV/assets"
	"github.com/stretchr/testify/suite"
)

type NoticeTestSuite struct {
	suite.Suite
}

func TestNotice(t *testing.T) {
	suite.Run(t, new(NoticeTestSuite))
}

func (s *NoticeTestSuite) TestLoadNoticeSuccessfully() {
	files := fstest.MapFS{
		"clip/001.ts": {Data: []byte("second")},
		"clip/000.ts": {Data: []byte("first")},
	}

	notice, err := broadcast.LoadNotice(files, "clip", 2*time.Second)

	s.Require().NoError(err)
	s.Equal([][]byte{[]byte("first"), []byte("second")}, notice.Segments)
	s.Equal(2*time.Second, notice.SegmentDuration)
}

func (s *NoticeTestSuite) TestLoadNoticeWithMissingFolder() {
	_, err := broadcast.LoadNotice(fstest.MapFS{}, "clip", 2*time.Second)

	s.ErrorIs(err, broadcast.ErrInvalidNotice)
}

func (s *NoticeTestSuite) TestLoadNoticeWithEmptyFolder() {
	files := fstest.MapFS{"clip": {Mode: fs.ModeDir}}

	_, err := broadcast.LoadNotice(files, "clip", 2*time.Second)

	s.ErrorIs(err, broadcast.ErrInvalidNotice)
}

func (s *NoticeTestSuite) TestEmbeddedSearchingVideoIsLoaded() {
	notice, err := broadcast.LoadNotice(assets.Files, "video/buscando-senal", 2*time.Second)

	s.Require().NoError(err)
	s.Len(notice.Segments, 30)
}
