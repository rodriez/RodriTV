package channeladmin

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
	// ErrChannelNotFound indicates the channel does not exist or was deleted.
	ErrChannelNotFound MissingResourceError = "channel not found"
	// ErrAPIUnavailable indicates RodriTV API could not serve the request.
	ErrAPIUnavailable InfrastructureError = "channel api unavailable"
)
