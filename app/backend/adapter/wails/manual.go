package wails

import (
	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/wailsapp/wails/v3/pkg/application"
)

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
	application.Get().Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "manual",
		Title:     "ARIADNE Manual",
		URL:       "/manual.html",
		Width:     800,
		Height:    600,
		MinWidth:  640,
		MinHeight: 480,
	})
}
