package channeladmin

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
