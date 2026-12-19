package wails

import "github.com/teru-0529/project-ariadne/app/backend/appbase"

// SECTION: Manual

// TYPE:
type Manual struct {
	appContext *appbase.AppContext
}

// FUNCTION: Constructor
func NewManual(appContext *appbase.AppContext) *Manual {
	return &Manual{
		appContext: appContext,
	}
}

// FUNCTION: Public Method
func (m *Manual) OpenManual(pageID string) {
	// TODO: Remove temporary logging when manual window handling is implemented.
	appbase.Info(m.appContext, "Manual requested: "+pageID)
}
