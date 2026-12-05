package wails

import (
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Error Conversion

// FUNCTION: Private Function
func toPublicError(_ error) *public.PublicError {
	// FUTURE: Convert errors based on their types.
	return &public.PublicError{
		Processed: true,
		Message:   "予期しないエラーが発生しました。",
	}
}
