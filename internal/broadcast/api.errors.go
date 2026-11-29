package broadcast

import (
	"encoding/json"
	"errors"
	"net/http"
)

// ApiError represents an API HTTP error in JSON format.
type ApiError struct {
	Status int      `json:"-"`
	Title  string   `json:"title,omitempty"`
	Detail string   `json:"detail,omitempty"`
	Errors []string `json:"errors,omitempty"`
}

// write writes the API error in JSON format.
// It receives w, the http.ResponseWriter to write the response to.
func (apiErr *ApiError) write(w http.ResponseWriter) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(apiErr.Status)
	_ = json.NewEncoder(w).Encode(apiErr)
}

// FromError converts a domain error into an HTTP ApiError.
// It receives err, the domain error to convert.
// It returns a 404 ApiError for a missing resource, 503 if it is not available
// yet, or 500 for any other error.
func FromError(err error) ApiError {
	if errors.As(err, new(MissingResourceError)) {
		return NewApiError(http.StatusNotFound, "Resource not exist", err.Error())
	}

	if errors.As(err, new(UnavailableError)) {
		return NewApiError(http.StatusServiceUnavailable, "Resource not available yet", err.Error())
	}

	return NewApiError(http.StatusInternalServerError, "Internal error")
}

// NewApiError creates a generic ApiError.
// It receives status, the HTTP status code; detail, the error description;
// and errors, an optional list of additional error messages.
// It returns the ApiError built with the title matching the status code.
func NewApiError(status int, detail string, errors ...string) ApiError {
	return ApiError{
		Status: status,
		Title:  http.StatusText(status),
		Detail: detail,
		Errors: errors,
	}
}
