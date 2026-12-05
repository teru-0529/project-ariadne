package wails

import (
	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/service"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Wails Boundary

// TYPE:
type Configure struct {
	appContext       *appbase.AppContext
	configureService *service.ConfigureService
}

// FUNCTION: Constructor
func NewConfigure(appContext *appbase.AppContext, configureService *service.ConfigureService) *Configure {
	return &Configure{
		appContext:       appContext,
		configureService: configureService,
	}
}

// FUNCTION: Public Method
func (c *Configure) GetApplicationInfo() *public.ApplicationInfo {
	return c.configureService.GetApplicationInfo()
}

// FUNCTION: Public Method
func (c *Configure) InitializeWorkspace() (*public.WorkspaceInitializationResult, error) {
	result, err := c.configureService.InitializeWorkspace()
	if err != nil {
		// FUTURE: Log the error.
		return nil, toPublicError(err)
	}
	return result, nil
}

// FUNCTION: Public Method
func (c *Configure) InitializeWorkspaceWithSetup(request public.WorkspaceSetupRequest) (*public.WorkspaceInitializationResult, error) {
	result, err := c.configureService.InitializeWorkspaceWithSetup(request)
	if err != nil {
		// FUTURE: Log the error.
		return nil, toPublicError(err)
	}
	return result, nil
}

// FUNCTION: Public Method
func (c *Configure) GetWorkspaceConfiguration() *public.WorkspaceConfiguration {
	return c.configureService.GetWorkspaceConfiguration()
}
