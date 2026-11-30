package channeladmin

import "fmt"

// MissingResourceError represents an error for a missing resource.
type MissingResourceError string

// Error returns the missing resource error message as a string.
func (e MissingResourceError) Error() string {
	return string(e)
}

// ValidationError represents a domain data validation error.
type ValidationError string

// Error returns the validation error message as a string.
func (e ValidationError) Error() string {
	return string(e)
}

// SignalError tells which signal of a channel is invalid.
type SignalError struct {
	// Number is the place of the signal in the channel, starting at 1.
	Number int
	Cause  error
}

// Error returns the message with the signal number.
func (e SignalError) Error() string {
	return fmt.Sprintf("signal %d: %v", e.Number, e.Cause)
}

// Unwrap returns the validation error of the signal.
func (e SignalError) Unwrap() error {
	return e.Cause
}

// InfrastructureError represents an infrastructure layer error.
type InfrastructureError string

// Error returns the infrastructure error message as a string.
func (e InfrastructureError) Error() string {
	return string(e)
}

const (
	// ErrInvalidName indicates the channel has no name.
	ErrInvalidName ValidationError = "invalid name"
	// ErrInvalidListPosition indicates the list position is missing or negative.
	ErrInvalidListPosition ValidationError = "invalid list position"
	// ErrRepeatedListPosition indicates another channel has the list position.
	ErrRepeatedListPosition ValidationError = "repeated list position"
	// ErrInvalidStatus indicates the status is neither active nor paused.
	ErrInvalidStatus ValidationError = "invalid status"
	// ErrEmptySignals indicates the channel has no signals.
	ErrEmptySignals ValidationError = "empty signals"
	// ErrTooManySignals indicates the channel has more signals than allowed.
	ErrTooManySignals ValidationError = "too many signals"
	// ErrInvalidSignalURL indicates a signal has no URL.
	ErrInvalidSignalURL ValidationError = "invalid signal url"
	// ErrInvalidSignalPriority indicates a signal priority is lower than 1.
	ErrInvalidSignalPriority ValidationError = "invalid signal priority"
	// ErrRepeatedPriority indicates two signals share a priority.
	ErrRepeatedPriority ValidationError = "repeated signal priority"
	// ErrInvalidRefreshRate indicates the refresh period is too short.
	ErrInvalidRefreshRate ValidationError = "invalid refresh rate"
	// ErrInvalidBufferSize indicates the buffer size is not positive.
	ErrInvalidBufferSize ValidationError = "invalid buffer size"
	// ErrRejectedByAPI indicates RodriTV API did not accept the data.
	ErrRejectedByAPI ValidationError = "rejected by the channel api"
	// ErrChannelNotFound indicates the channel does not exist or was deleted.
	ErrChannelNotFound MissingResourceError = "channel not found"
	// ErrAPIUnavailable indicates RodriTV API could not serve the request.
	ErrAPIUnavailable InfrastructureError = "channel api unavailable"
	// ErrCoreUnavailable indicates RodriTV Core could not serve the request.
	ErrCoreUnavailable InfrastructureError = "core unavailable"
	// ErrListNotReloaded indicates Core kept its previous channel list.
	ErrListNotReloaded InfrastructureError = "channel list not reloaded"
)
