// Package errors holds the domain errors shared across the ride service and
// maps them to HTTP status codes, so handlers respond consistently.
package errors

import (
	"errors"
	"net/http"
)

var (
	ErrNoDriversAvailable     = errors.New("no drivers available")
	ErrNotFound               = errors.New("resource not found")
	ErrInvalidStateTransition = errors.New("invalid ride state transition")
	ErrForbidden              = errors.New("not allowed to perform this action")
	ErrDriverOffline          = errors.New("driver is offline")
	ErrValidation             = errors.New("validation failed")
	ErrUnauthorized           = errors.New("unauthorized")
	ErrConflict               = errors.New("conflict")
)

// HTTPStatus picks the response status for an error returned by a service.
func HTTPStatus(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, ErrInvalidStateTransition),
		errors.Is(err, ErrDriverOffline),
		errors.Is(err, ErrConflict):
		return http.StatusConflict
	case errors.Is(err, ErrValidation):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
