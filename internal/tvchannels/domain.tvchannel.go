package tvchannels

import (
	"slices"
	"time"
)

// TVChannelStatus represents the status of a TV channel.
// Possible values are "ACTIVE", "PAUSED" and "DELETED".
type TVChannelStatus string

const (
	// TVChannelStatusActive indicates the channel is active.
	TVChannelStatusActive TVChannelStatus = "ACTIVE"
	// TVChannelStatusPaused indicates the channel is paused.
	TVChannelStatusPaused TVChannelStatus = "PAUSED"
	// TVChannelStatusDeleted indicates the channel was deleted.
	TVChannelStatusDeleted TVChannelStatus = "DELETED"
)

// TvChannelValidStatuses holds the list of valid channel statuses.
var TvChannelValidStatuses []TVChannelStatus = []TVChannelStatus{
	TVChannelStatusActive,
	TVChannelStatusPaused,
	TVChannelStatusDeleted,
}

// TvChannel represents a TV channel of the domain, with its name,
// list position, status, signals and timestamps.
type TvChannel struct {
	ID           string
	Name         string
	Logo         string
	ListPosition int
	Status       TVChannelStatus
	Signals      TvSignalSet
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Empty reports whether the channel is empty.
// It returns true when all channel fields hold their zero value.
func (c *TvChannel) Empty() bool {
	return c.ID == "" &&
		c.Name == "" &&
		c.Logo == "" &&
		c.ListPosition == 0 &&
		c.Status == "" &&
		c.Signals.Empty() &&
		c.CreatedAt.IsZero() &&
		c.UpdatedAt.IsZero()
}

// Validate checks that the channel fields are valid.
// It returns nil if the channel is valid; otherwise it returns a
// validation error (ErrInvalidName, ErrInvalidListPosition,
// ErrInvalidStatus, ErrEmptySignals or the signals error).
func (c *TvChannel) Validate() error {
	if c.Name == "" {
		return ErrInvalidName
	}

	if c.ListPosition < 0 {
		return ErrInvalidListPosition
	}

	if !slices.Contains(TvChannelValidStatuses, c.Status) {
		return ErrInvalidStatus
	}

	if c.Signals.Empty() {
		return ErrEmptySignals
	}

	if err := c.Signals.Validate(); err != nil {
		return err
	}

	return nil
}
