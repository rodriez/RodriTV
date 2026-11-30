package channeladmin

import (
	"errors"
	"net/http"
)

// alertsTarget is the element of the page that shows the errors.
const alertsTarget = "#alerts"

// ViewError represents an error shown to the administrator.
type ViewError struct {
	Status  int
	Message string
}

// write writes the error as an HTML fragment, telling HTMX to show it in the
// alerts area instead of replacing the element that made the request.
// It receives w, the http.ResponseWriter to write to.
func (viewErr *ViewError) write(w http.ResponseWriter) {
	w.Header().Set("HX-Retarget", alertsTarget)
	w.Header().Set("HX-Reswap", "innerHTML")
	sendHTML(w, viewErr.Status, "alert", viewErr)
}

// FromError converts a domain error into an ViewError.
// It receives err, the domain error to convert.
// It returns a 404 error for a missing resource, a 502 one if the API failed,
// or a 500 one for any other error.
func FromError(err error) ViewError {
	if errors.As(err, new(MissingResourceError)) {
		return ViewError{Status: http.StatusNotFound, Message: "El canal ya no existe. Actualiza la lista."}
	}

	if errors.As(err, new(InfrastructureError)) {
		return ViewError{Status: http.StatusBadGateway, Message: "No se pudo hablar con RodriTV API. Revisa que esté en marcha y vuelve a intentar."}
	}

	return ViewError{Status: http.StatusInternalServerError, Message: "Ocurrió un error inesperado."}
}

// ForbiddenOrigin responds to a request sent by another site.
//
// Parameters:
//   - w: response writer.
//   - r: rejected request.
func ForbiddenOrigin(w http.ResponseWriter, r *http.Request) {
	viewErr := ViewError{Status: http.StatusForbidden, Message: "Petición rechazada: viene de otro origen."}
	viewErr.write(w)
}
