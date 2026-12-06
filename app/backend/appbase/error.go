package appbase

import (
	"errors"
	"fmt"
)

// SECTION: Common Errors

var (
	ErrConfigurationNotFound = errors.New("configuration not found")
	ErrFileNotFound          = errors.New("file not found")
	ErrFileAlreadyExists     = errors.New("file already exists")
	ErrReadFailure           = errors.New("read failure")
	ErrWriteFailure          = errors.New("write failure")
	ErrInvalidData           = errors.New("invalid data")
	ErrUnexpectedError       = errors.New("unexpected error")
)

// SECTION: Unsupported Schema Version Error

// TYPE:
type UnsupportedSchemaVersionError struct {
	ActualVersion     int
	SupportedVersions []int
}

// FUNCTION: Public Method
func (e *UnsupportedSchemaVersionError) Error() string {
	return fmt.Sprintf(
		"unsupported schema version: actual=%d, supported=%v",
		e.ActualVersion,
		e.SupportedVersions,
	)
}

// SECTION: Model Validation Error

// TYPE:
type ModelValidationError struct {
	Model  string
	Field  string
	Detail string
}

// FUNCTION: Public Method
func (e *ModelValidationError) Error() string {
	return fmt.Sprintf("invalid model: %s.%s: %s", e.Model, e.Field, e.Detail)
}
