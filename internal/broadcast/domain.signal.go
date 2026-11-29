// Package broadcast relays the signal of each channel to its viewers.
package broadcast

import "time"

// MaxBufferDelay caps the configured buffer to protect memory.
const MaxBufferDelay = 120 * time.Second

// Signal is a streaming source of a channel.
type Signal struct {
	URL           string
	Priority      int
	NeedBrowser   bool
	NeedRefresh   bool
	RefreshRate   time.Duration
	BufferEnabled bool
	BufferSize    time.Duration
}

// BufferDelay is how much video must be held back before delivering it.
// It returns zero when the buffer is disabled, and at most MaxBufferDelay.
func (sig *Signal) BufferDelay() time.Duration {
	if !sig.BufferEnabled {
		return 0
	}

	return min(sig.BufferSize, MaxBufferDelay)
}
