package factory

import (
	"github.com/teru-0529/project-ariadne/app/backend/adapter/persistence"
	"github.com/teru-0529/project-ariadne/app/backend/adapter/wails"
	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/service"
)

// SECTION: Factory

// FUNCTION: Public Function
func CreateConfigureService(appContext *appbase.AppContext) *service.ConfigureService {
	workspaceRepository := persistence.NewWorkspaceRepository(appContext)
	return service.NewConfigureService(appContext, workspaceRepository)
}

// FUNCTION: Public Function
func CreateConfigureBinding(appContext *appbase.AppContext) *wails.Configure {
	configureService := CreateConfigureService(appContext)
	return wails.NewConfigure(appContext, configureService)
}

// FUNCTION: Public Function
func CreateManualBinding(appContext *appbase.AppContext) *wails.Manual {
	return wails.NewManual(appContext)
}
