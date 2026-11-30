package channellist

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
	// ErrChannelNotFound indicates the channel is not in the published list.
	ErrChannelNotFound MissingResourceError = "channel not found"
	// ErrListNotAvailable indicates the channel list was never loaded.
	ErrListNotAvailable MissingResourceError = "channel list not available"
	// ErrSourceUnavailable indicates the channels could not be read from their source.
	ErrSourceUnavailable InfrastructureError = "channel source unavailable"
	// ErrListNotSaved indicates the channel list could not be stored.
	ErrListNotSaved InfrastructureError = "channel list not saved"
)
