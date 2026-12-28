package model

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
)

// SECTION: Service ID Validation

// FUNCTION: Private Function
func validateServiceID(id string) error {
	var detail string

	switch {
	case !isValidServiceIDLength(id):
		detail = "must be between 1 and 30 characters"
	case !isValidServiceIDCharacters(id):
		detail = "must contain only lowercase letters, digits and hyphens"
	case !isValidServiceIDStart(id):
		detail = "must start with a lowercase letter"
	case !isValidServiceIDEnd(id):
		detail = "must end with a lowercase letter or digit"
	case isReservedDeviceName(id):
		detail = "must not be a reserved device name"
	default:
		return nil
	}

	return &appbase.ModelValidationError{
		Model:  "Service",
		Field:  "ID",
		Detail: detail,
	}
}

// FUNCTION: Private Function
func isValidServiceIDLength(id string) bool {
	return len(id) >= 1 && len(id) <= 30
}

// FUNCTION: Private Function
func isValidServiceIDCharacters(id string) bool {
	for _, c := range id {
		if !(c >= 'a' && c <= 'z') &&
			!(c >= '0' && c <= '9') &&
			c != '-' {
			return false
		}
	}
	return true
}

// FUNCTION: Private Function
func isValidServiceIDStart(id string) bool {
	return len(id) > 0 &&
		id[0] >= 'a' && id[0] <= 'z'
}

// FUNCTION: Private Function
func isValidServiceIDEnd(id string) bool {
	if len(id) == 0 {
		return false
	}

	c := id[len(id)-1]
	return (c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9')
}

// FUNCTION: Private Function
func isReservedDeviceName(id string) bool {
	switch id {
	case "con", "prn", "aux", "nul",
		"com1", "com2", "com3", "com4", "com5",
		"com6", "com7", "com8", "com9",
		"lpt1", "lpt2", "lpt3", "lpt4", "lpt5",
		"lpt6", "lpt7", "lpt8", "lpt9":
		return true
	default:
		return false
	}
}

// SECTION: Service Name Validation

// FUNCTION: Private Function
func validateServiceName(name string) error {
	var detail string

	switch {
	case !isValidServiceNameLength(name):
		detail = "must not exceed 50 characters"
	case !isValidServiceNameContent(name):
		detail = "must not be empty or whitespace only"
	case !isValidServiceNameCharacters(name):
		detail = "must not contain line breaks or control characters"
	default:
		return nil
	}

	return &appbase.ModelValidationError{
		Model:  "Service",
		Field:  "Name",
		Detail: detail,
	}
}

// FUNCTION: Private Function
func isValidServiceNameLength(name string) bool {
	return utf8.RuneCountInString(name) <= 50
}

// FUNCTION: Private Function
func isValidServiceNameContent(name string) bool {
	return strings.TrimSpace(name) != ""
}

// FUNCTION: Private Function
func isValidServiceNameCharacters(name string) bool {
	for _, c := range name {
		if unicode.IsControl(c) ||
			c == '\u2028' ||
			c == '\u2029' {
			return false
		}
	}
	return true
}
