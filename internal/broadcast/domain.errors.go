package broadcast

// MissingResourceError represents an error for a missing resource.
type MissingResourceError string

// Error returns the missing resource error message as a string.
func (e MissingResourceError) Error() string {
	return string(e)
}

// UnavailableError represents a resource that cannot be served yet.
type UnavailableError string

// Error returns the unavailable error message as a string.
func (e UnavailableError) Error() string {
	return string(e)
}

// InfrastructureError represents an infrastructure layer error.
type InfrastructureError string

// Error returns the infrastructure error message as a string.
func (e InfrastructureError) Error() string {
	return string(e)
}

const (
	// ErrChannelNotPlayable indicates the channel is not listed or has no supported signal.
	ErrChannelNotPlayable MissingResourceError = "channel not playable"
	// ErrSegmentNotFound indicates the segment is not retained.
	ErrSegmentNotFound MissingResourceError = "segment not found"
	// ErrNotReady indicates the broadcast has no video yet.
	ErrNotReady UnavailableError = "broadcast not ready"
	// ErrSignalLost indicates the signal stopped responding.
	ErrSignalLost InfrastructureError = "signal lost"
	// ErrSourceRequest indicates a request to the source failed.
	ErrSourceRequest InfrastructureError = "source request failed"
	// ErrSourceStatus indicates the source answered with an error status.
	ErrSourceStatus InfrastructureError = "source answered with an error status"
	// ErrInvalidPlaylist indicates the source did not return a usable playlist.
	ErrInvalidPlaylist InfrastructureError = "invalid source playlist"
	// ErrEmptySegment indicates the source returned an empty segment.
	ErrEmptySegment InfrastructureError = "empty segment"
	// ErrStalledSource indicates the source stopped publishing new segments.
	ErrStalledSource InfrastructureError = "source stalled"
)
