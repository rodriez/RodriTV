package channeladmin

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
)

// alertsTarget is the element of the page that shows the errors.
const alertsTarget = "#alerts"

// validationMessages explains each validation error to the administrator.
var validationMessages = map[ValidationError]string{
	ErrInvalidName:           "Falta el nombre del canal.",
	ErrInvalidListPosition:   "La posición debe ser un número, 0 o mayor.",
	ErrRepeatedListPosition:  "Otro canal ya usa esa posición.",
	ErrInvalidStatus:         "El estado debe ser activo o pausado.",
	ErrEmptySignals:          "El canal necesita al menos una señal.",
	ErrTooManySignals:        "Un canal admite hasta 5 señales.",
	ErrInvalidSignalURL:      "falta la URL.",
	ErrInvalidSignalPriority: "la prioridad debe ser un número, 1 o mayor.",
	ErrRepeatedPriority:      "otra señal ya usa esa prioridad.",
	ErrInvalidRefreshRate:    "el refresco debe ser de 5 segundos o más.",
	ErrInvalidBufferSize:     "el buffer debe ser mayor que 0 segundos.",
	ErrRejectedByAPI:         "RodriTV API rechazó los datos del canal.",
}

// ViewError represents an error shown to the administrator.
type ViewError struct {
	Status  int
	Message string
}

// write writes the error as an HTML fragment, telling HTMX to show it in the
// alerts area instead of replacing the element that made the request.
// It receives w, the http.ResponseWriter to write to, and views, the templates.
func (viewErr *ViewError) write(w http.ResponseWriter, views *template.Template) {
	w.Header().Set("HX-Retarget", alertsTarget)
	w.Header().Set("HX-Reswap", "innerHTML")
	sendHTML(w, views, viewErr.Status, "alert", viewErr)
}

// FromError converts a domain error into an ViewError.
// It receives err, the domain error to convert.
// It returns a 422 error for invalid data, a 404 error for a missing resource, a 502 one if the API or Core failed,
// or a 500 one for any other error.
func FromError(err error) ViewError {
	var invalid ValidationError
	if errors.As(err, &invalid) {
		message := validationMessages[invalid]

		var signal SignalError
		if errors.As(err, &signal) {
			message = fmt.Sprintf("Señal %d: %s", signal.Number, message)
		}

		return ViewError{Status: http.StatusUnprocessableEntity, Message: message}
	}

	if errors.As(err, new(MissingResourceError)) {
		return ViewError{Status: http.StatusNotFound, Message: "El canal ya no existe. Actualiza la lista."}
	}

	if errors.Is(err, ErrListNotReloaded) {
		return ViewError{Status: http.StatusBadGateway, Message: "No se pudo actualizar; se conserva la anterior."}
	}

	if errors.Is(err, ErrCoreUnavailable) {
		return ViewError{Status: http.StatusBadGateway, Message: "No se pudo hablar con RodriTV Core. Revisa que esté en marcha y vuelve a intentar."}
	}

	if errors.As(err, new(InfrastructureError)) {
		return ViewError{Status: http.StatusBadGateway, Message: "No se pudo hablar con RodriTV API. Revisa que esté en marcha y vuelve a intentar."}
	}

	return ViewError{Status: http.StatusInternalServerError, Message: "Ocurrió un error inesperado."}
}

// ViewErrBadForm creates the error for a form that cannot be read.
// It returns the ViewError with status 400.
func ViewErrBadForm() ViewError {
	return ViewError{Status: http.StatusBadRequest, Message: "No se pudo leer el formulario."}
}
