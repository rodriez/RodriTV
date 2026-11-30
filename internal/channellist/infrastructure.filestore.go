package channellist

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

// FileChannelStore keeps the published list in a JSON file. The file holds the
// signal URLs, with their keys, so only the owner can read it.
type FileChannelStore struct {
	path string
}

// NewFileChannelStore creates a FileChannelStore.
//
// Parameters:
//   - path: file where the list is kept; its folder is created when needed.
//
// Returns the store.
func NewFileChannelStore(path string) FileChannelStore {
	return FileChannelStore{
		path: path,
	}
}

// Save writes the list to a temporary file and then renames it over the stored
// one, so a reader never finds it half written.
//
// Parameters:
//   - channels: list to keep.
//
// Returns ErrListNotSaved if it cannot be written, keeping the previous file.
func (store *FileChannelStore) Save(channels []Channel) error {
	records := []ChannelRecord{}
	for _, c := range channels {
		records = append(records, ChannelRecordBuilder(c).build())
	}

	if err := store.replace(records); err != nil {
		slog.Error("error saving the channel list", "path", store.path, "error", err)
		return ErrListNotSaved
	}

	return nil
}

// replace overwrites the file with the records in a single step.
//
// Parameters:
//   - records: content of the file.
//
// Returns the file system error, if any.
func (store *FileChannelStore) replace(records []ChannelRecord) error {
	dir := filepath.Dir(store.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	// CreateTemp gives the file 0600 permissions, which the rename keeps.
	tmp, err := os.CreateTemp(dir, filepath.Base(store.path)+".*")
	if err != nil {
		return err
	}
	// After the rename there is nothing left to remove.
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if err := json.NewEncoder(tmp).Encode(records); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), store.path)
}

// Read returns the stored list.
//
// Returns the channels, or ErrListNotAvailable if the file does not exist or is
// damaged.
func (store *FileChannelStore) Read() ([]Channel, error) {
	content, err := os.ReadFile(store.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrListNotAvailable
	}
	if err != nil {
		slog.Error("error reading the channel list", "path", store.path, "error", err)
		return nil, ErrListNotAvailable
	}

	var records []ChannelRecord
	if err := json.Unmarshal(content, &records); err != nil || records == nil {
		slog.Error("damaged channel list", "path", store.path, "error", err)
		return nil, ErrListNotAvailable
	}

	channels := make([]Channel, len(records))
	for i, rec := range records {
		channels[i] = rec.ToChannel()
	}

	return channels, nil
}
