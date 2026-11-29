package tvchannels

import (
	"encoding/json"
	"errors"
	"net/http"
)

// ApiError represents an API HTTP error in JSON format.
type ApiError struct {
	Status int      `json:"-"`
	URL    string   `json:"type,omitempty"`
	Title  string   `json:"title,omitempty"`
	Detail string   `json:"detail,omitempty"`
	Errors []string `json:"errors,omitempty"`
}

// write writes the API error in JSON format.
// It receives w, the http.ResponseWriter to write the response to,
// using the status code defined in the ApiError.
func (apiErr *ApiError) write(w http.ResponseWriter) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(apiErr.Status)
	_ = json.NewEncoder(w).Encode(apiErr)
}

// FromError converts a domain error into an HTTP ApiError.
// It receives err, the domain error to convert (ValidationError,
// MissingResourceError or any other).
// It returns a 400 ApiError for validation errors, 404 for a missing
// resource, or 500 for any other error.
func FromError(err error) ApiError {
	if errors.As(err, new(ValidationError)) {
		return ApiErrBadRequest("One or more field are invalid", err.Error())
	} else if errors.As(err, new(MissingResourceError)) {
		return ApiErrNotFound("Resource not exist", err.Error())
	} else {
		return ApiErrInternal("Internal error")
	}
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

// ApiErrBadRequest creates an ApiError with status 400 (Bad Request).
// It receives detail, the error description, and errors, optional additional messages.
// It returns the built ApiError.
func ApiErrBadRequest(detail string, errors ...string) ApiError {
	return NewApiError(http.StatusBadRequest, detail, errors...)
}

// ApiErrInternal creates an ApiError with status 500 (Internal Server Error).
// It receives detail, the error description, and errors, optional additional messages.
// It returns the built ApiError.
func ApiErrInternal(detail string, errors ...string) ApiError {
	return NewApiError(http.StatusInternalServerError, detail, errors...)
}

// ApiErrNotFound creates an ApiError with status 404 (Not Found).
// It receives detail, the error description, and errors, optional additional messages.
// It returns the built ApiError.
func ApiErrNotFound(detail string, errors ...string) ApiError {
	return NewApiError(http.StatusNotFound, detail, errors...)
}
