package errors

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/Shyp/go-dberror"

	"github.com/pkg/errors"
)

// Service service error
type Service struct {
	message string
	details string
	code    string
	status  int
}

// Error comply with error interface
func (s Service) Error() string {
	return s.details
}

// Message returns the associated message
func (s Service) Message() string {
	return s.message
}

// Code returns the associated code
func (s Service) Code() string {
	return s.code
}

// Status returns the HTTP status associated with the error
func (s Service) Status() int {
	return s.status
}

// New helper method to new error
func New(message string, args ...interface{}) error {
	return errors.New(fmt.Sprintf(message, args...))
}

// NewServiceError returns a new error of type Service
func NewServiceError(message string, details string, code string, status int) error {
	return &Service{message, details, code, status}
}

// Wrap helper method to wrap errors
func Wrap(err error, message string) error {
	return errors.Wrap(err, message)
}

// Wrapf helper method to wrapf errors
func Wrapf(err error, message string, args ...interface{}) error {
	return errors.Wrapf(err, message, args...)
}

// Cause return the cause of a wrapped error by Wrapfv bPP
func Cause(err error) error {
	return errors.Cause(err)
}

// FromError returns a Service from the given error
func FromError(err error) Service {
	return Service{
		details: err.Error(),
		status:  http.StatusInternalServerError,
	}
}

// Missing returns whether or not the error is a missing type
func Missing(err error) bool {
	if err == nil {
		return false
	}

	return errors.Cause(err) == sql.ErrNoRows
}

// ServiceError returns a service error associated with the error
// or a generic one
func ServiceError(err error) Service {
	switch s := err.(type) {
	case *Service:
		return Service{
			message: s.Message(),
			details: s.Error(),
			code:    s.Code(),
			status:  s.Status(),
		}
	default:
		return FromError(err)
	}
}

// WriteDBError write a error of db
func WriteDBError(err error, status ...int) error {
	if err == nil {
		return nil
	}

	if len(status) > 0 {
		return &Service{"Specific Error", err.Error(), "", status[0]}
	}

	if Missing(err) {
		return &Service{"Not found rows", "Not found rows", "", http.StatusNotFound}
	}

	const (
		codeNumericValueOutOfRange    = "22003"
		codeInvalidTextRepresentation = "22P02"
		codeNotNullViolation          = "23502"
		codeForeignKeyViolation       = "23503"
		codeUniqueViolation           = "23505"
		codeCheckViolation            = "23514"
		codeLockNotAvailable          = "55P03"
	)

	dberr := dberror.GetError(errors.Cause(err))

	switch pqerr := dberr.(type) {
	case *dberror.Error:
		switch string(pqerr.Code) {
		case codeNumericValueOutOfRange:
			return &Service{pqerr.Message, pqerr.Detail, pqerr.Code, http.StatusBadRequest}
		case codeInvalidTextRepresentation:
			return &Service{pqerr.Message, pqerr.Detail, pqerr.Code, http.StatusBadRequest}
		case codeNotNullViolation:
			return &Service{pqerr.Message, pqerr.Detail, pqerr.Code, http.StatusBadRequest}
		case codeForeignKeyViolation:
			return &Service{pqerr.Message, pqerr.Detail, pqerr.Code, http.StatusBadRequest}
		case codeUniqueViolation:
			return &Service{pqerr.Message, pqerr.Detail, pqerr.Code, http.StatusConflict}
		case codeCheckViolation:
			return &Service{pqerr.Message, pqerr.Detail, pqerr.Code, http.StatusConflict}
		case codeLockNotAvailable:
			return &Service{pqerr.Message, pqerr.Detail, pqerr.Code, http.StatusConflict}
		}
	}

	return &Service{"Generic Error", "Check logs for more info", "", http.StatusInternalServerError}
}
