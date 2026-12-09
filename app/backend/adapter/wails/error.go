package wails

import (
	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Error Conversion

// FUNCTION: Private Function
func handleError(ctx *appbase.AppContext, err error) *public.BackendError {
	appbase.Error(ctx, err)

	// FUTURE: Convert errors based on their types.
	return &public.BackendError{
		ErrorType: "Backend",
		Message:   "予期しないエラーが発生しました。",
	}
}
