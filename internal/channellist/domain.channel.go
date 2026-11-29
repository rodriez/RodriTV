// Package channellist holds the list of channels RodriTV Core publishes to
// the viewers.
package channellist

// ChannelStatus represents the status of a channel as reported by its source.
type ChannelStatus string

const (
	// ChannelStatusActive indicates the channel is published in the list.
	ChannelStatusActive ChannelStatus = "ACTIVE"
)

// Channel represents an entry of the list the viewer sees.
type Channel struct {
	ID           string
	Name         string
	Logo         string
	ListPosition int
	Status       ChannelStatus
	Signals      []Signal
}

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

// Active reports whether the channel belongs to the published list.
// It returns true when the channel status is ACTIVE.
func (c *Channel) Active() bool {
	return c.Status == ChannelStatusActive
}
