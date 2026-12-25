package factory

import (
	"github.com/teru-0529/project-ariadne/app/backend/adapter/persistence"
	"github.com/teru-0529/project-ariadne/app/backend/adapter/wails"
	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/service"
)

// SECTION: Factory

// FUNCTION: Public Function
func CreateConfigureBinding(appContext *appbase.AppContext) *wails.Configure {
	workspaceRepository := persistence.NewWorkspaceRepository(appContext)
	configureService := service.NewConfigureService(appContext, workspaceRepository)
	return wails.NewConfigure(appContext, configureService)
}

// FUNCTION: Public Function
func CreateServiceManagementBinding(appContext *appbase.AppContext) *wails.ServiceManagement {
	workspaceRepository := persistence.NewWorkspaceRepository(appContext)
	serviceManagementService := service.NewServiceManagementService(appContext, workspaceRepository)
	return wails.NewServiceManagement(appContext, serviceManagementService)
}

// FUNCTION: Public Function
func CreateManualBinding(appContext *appbase.AppContext) *wails.Manual {
	return wails.NewManual(appContext)
}
