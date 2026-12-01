package broadcast

import (
	"io/fs"
	"time"
)

// LoadNotice reads a notice video from a folder with its segments, which are
// played in name order.
//
// Parameters:
//   - files: file system that holds the folder.
//   - folder: name of the folder.
//   - segmentDuration: how long each segment lasts.
//
// Returns the notice, or ErrInvalidNotice if it cannot be read or is empty.
func LoadNotice(files fs.FS, folder string, segmentDuration time.Duration) (Notice, error) {
	entries, err := fs.ReadDir(files, folder)
	if err != nil {
		return Notice{}, ErrInvalidNotice
	}

	notice := Notice{SegmentDuration: segmentDuration}
	for _, entry := range entries {
		data, err := fs.ReadFile(files, folder+"/"+entry.Name())
		if err != nil {
			return Notice{}, ErrInvalidNotice
		}
		notice.Segments = append(notice.Segments, data)
	}

	if notice.Empty() {
		return Notice{}, ErrInvalidNotice
	}

	return notice, nil
}
