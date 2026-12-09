package wails

import (
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Error Conversion

// TODO: Add AppContext and name the error parameter.
// FUNCTION: Private Function
func handleError(_ error) *public.BackendError {
	// TODO: Log the original error before converting it to BackendError.
	// FUTURE: Convert errors based on their types.
	return &public.BackendError{
		ErrorType: "Backend",
		Message:   "予期しないエラーが発生しました。",
	}
}
