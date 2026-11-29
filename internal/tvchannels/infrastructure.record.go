package tvchannels

import (
	"encoding/json"

	"github.com/rodriez/RodriTV/internal/sqlc"
)

// Record is an alias of the sqlc.Channel database record that
// allows converting it into a domain TvChannel.
type Record sqlc.Channel

// ToTvChannel converts the database record into a domain TvChannel,
// deserializing the signals stored as JSON.
// It returns the resulting TvChannel or ErrInvalidStoredJson if the
// signals JSON is invalid.
func (r Record) ToTvChannel() (TvChannel, error) {
	var signals TvSignalSet

	err := json.Unmarshal(r.Signals, &signals)
	if err != nil {
		return TvChannel{}, ErrInvalidStoredJson
	}

	channel := TvChannel{
		ID:           r.ID,
		Name:         r.Name,
		Logo:         r.Logo,
		ListPosition: int(r.ListPosition),
		Status:       TVChannelStatus(r.Status),
		Signals:      signals,
		CreatedAt:    r.CreatedAt.Time,
		UpdatedAt:    r.UpdatedAt.Time,
	}

	return channel, nil
}
