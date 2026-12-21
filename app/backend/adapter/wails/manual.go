package wails

import (
	"net/url"
	"sync"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// SECTION: Manual

// TYPE:
type Manual struct {
	appContext *appbase.AppContext
	mu         sync.Mutex
}

// FUNCTION: Constructor
func NewManual(appContext *appbase.AppContext) *Manual {
	return &Manual{
		appContext: appContext,
	}
}

// FUNCTION: Public Method
func (m *Manual) OpenManual(pageID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	app := application.Get()

	if window, exists := app.Window.GetByName("manual"); exists {
		window.DispatchWailsEvent(&application.CustomEvent{
			Name: "manual:open",
			Data: pageID,
		})
		window.Focus()
		return
	}

	manualURL := url.URL{
		Path: "/manual.html",
		RawQuery: url.Values{
			"pageId": {pageID},
		}.Encode(),
	}

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "manual",
		Title:     "ARIADNE Manual",
		URL:       manualURL.String(),
		Width:     800,
		Height:    600,
		MinWidth:  800,
		MaxWidth:  800,
		MinHeight: 480,
	})
}
