package channeladmin

import "slices"

const (
	// maxSignals is how many signals a channel can have.
	maxSignals = 5
	// minRefreshRateSeconds is the shortest refresh period of a signal.
	minRefreshRateSeconds = 5
)

// ChannelStatus is the situation of a channel.
type ChannelStatus string

const (
	// ChannelStatusActive indicates the channel is active.
	ChannelStatusActive ChannelStatus = "ACTIVE"
	// ChannelStatusPaused indicates the channel is paused.
	ChannelStatusPaused ChannelStatus = "PAUSED"
	// ChannelStatusDeleted indicates the channel was deleted.
	ChannelStatusDeleted ChannelStatus = "DELETED"
)

// Signal is a streaming source of a channel.
type Signal struct {
	URL                string
	Priority           int
	NeedBrowser        bool
	NeedRefresh        bool
	RefreshRateSeconds int
	BufferEnabled      bool
	BufferSize         int
}

// Validate checks the signal on its own.
// It returns the first ValidationError found, or nil.
func (sig *Signal) Validate() error {
	if sig.URL == "" {
		return ErrInvalidSignalURL
	}

	if sig.Priority < 1 {
		return ErrInvalidSignalPriority
	}

	if sig.NeedRefresh && sig.RefreshRateSeconds < minRefreshRateSeconds {
		return ErrInvalidRefreshRate
	}

	if sig.BufferEnabled && sig.BufferSize <= 0 {
		return ErrInvalidBufferSize
	}

	return nil
}

// Channel is a channel as managed by the administrator.
type Channel struct {
	ID           string
	Name         string
	Logo         string
	ListPosition int
	Status       ChannelStatus
	Signals      []Signal
}

// Empty reports whether the channel does not exist.
// It returns true when the channel has no ID.
func (c *Channel) Empty() bool {
	return c.ID == ""
}

// Managed reports whether the administrator can see and change the channel.
// It returns true for active and paused channels.
func (c *Channel) Managed() bool {
	return c.Status == ChannelStatusActive || c.Status == ChannelStatusPaused
}

// Validate checks the rules of the API plus the ones only the Web controls:
// list positions are not repeated among channels, nor priorities in a channel.
//
// Parameters:
//   - registered: every registered channel, which may include this one.
//
// Returns the first ValidationError found, wrapped in a SignalError if it is
// about a signal, or nil.
func (c *Channel) Validate(registered []Channel) error {
	if c.Name == "" {
		return ErrInvalidName
	}

	if c.ListPosition < 0 {
		return ErrInvalidListPosition
	}

	taken := slices.ContainsFunc(registered, func(other Channel) bool {
		return other.ID != c.ID && other.Managed() && other.ListPosition == c.ListPosition
	})
	if taken {
		return ErrRepeatedListPosition
	}

	if !c.Managed() {
		return ErrInvalidStatus
	}

	if len(c.Signals) == 0 {
		return ErrEmptySignals
	}

	if len(c.Signals) > maxSignals {
		return ErrTooManySignals
	}

	priorities := map[int]bool{}
	for i, sig := range c.Signals {
		if err := sig.Validate(); err != nil {
			return SignalError{Number: i + 1, Cause: err}
		}

		if priorities[sig.Priority] {
			return SignalError{Number: i + 1, Cause: ErrRepeatedPriority}
		}
		priorities[sig.Priority] = true
	}

	return nil
}
