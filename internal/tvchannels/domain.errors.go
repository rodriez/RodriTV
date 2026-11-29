package tvchannels

// ValidationError represents a domain data validation error.
type ValidationError string

// Error returns the validation error message as a string.
func (e ValidationError) Error() string {
	return string(e)
}

// MissingResourceError represents an error for a missing resource.
type MissingResourceError string

// Error returns the missing resource error message as a string.
func (e MissingResourceError) Error() string {
	return string(e)
}

// InfrastructureError represents an infrastructure layer error.
type InfrastructureError string

// Error returns the infrastructure error message as a string.
func (e InfrastructureError) Error() string {
	return string(e)
}

const (
	// ErrInvalidName indicates the channel name is invalid.
	ErrInvalidName ValidationError = "invalid name"
	// ErrInvalidListPosition indicates the list position is invalid.
	ErrInvalidListPosition ValidationError = "invalid listPosition"
	// ErrInvalidStatus indicates the channel status is invalid.
	ErrInvalidStatus ValidationError = "invalid status"
	// ErrEmptySignals indicates the channel has no signals.
	ErrEmptySignals ValidationError = "empty signals"
	// ErrInvalidSignalURL indicates a signal URL is invalid.
	ErrInvalidSignalURL ValidationError = "invalid signals[].url"
	// ErrInvalidSignalPriority indicates a signal priority is invalid.
	ErrInvalidSignalPriority ValidationError = "invalid signals[].priority"
	// ErrInvalidRefreshRateSeconds indicates the refresh rate is invalid.
	ErrInvalidRefreshRateSeconds ValidationError = "invalid signals[].refreshRateSeconds"
	// ErrInvalidBufferSize indicates the buffer size is invalid.
	ErrInvalidBufferSize ValidationError = "invalid signals[].bufferSize"
	// ErrInvalidID indicates the requested ID does not match an existing resource.
	ErrInvalidID MissingResourceError = "invalid id"
	// ErrInternal indicates an unexpected internal error.
	ErrInternal InfrastructureError = "internal error"
	// ErrInvalidStoredJson indicates the stored JSON is invalid.
	ErrInvalidStoredJson InfrastructureError = "invalid saved json"
	// ErrDBInternal indicates an internal database error.
	ErrDBInternal InfrastructureError = "db internal error"
)
