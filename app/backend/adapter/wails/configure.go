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
	// TODO: Implement initialization result conversion.
	_ = c.configureService.InitializeWorkspace()

	return &public.WorkspaceInitializationResult{
		Status: public.Ready,
	}, nil
}

// FUNCTION: Public Method
func (c *Configure) CreateWorkspace(workspacePath string) (*public.WorkspaceInitializationResult, error) {
	// TODO: Implement initialization result conversion.
	_ = c.configureService.CreateWorkspace(workspacePath)

	return &public.WorkspaceInitializationResult{
		Status: public.Ready,
	}, nil
}

// FUNCTION: Public Method
func (c *Configure) OpenWorkspace(ariadneFilePath string) (*public.WorkspaceInitializationResult, error) {
	// TODO: Implement initialization result conversion.
	_ = c.configureService.OpenWorkspace(ariadneFilePath)

	return &public.WorkspaceInitializationResult{
		Status: public.Ready,
	}, nil
}

// FUNCTION: Public Method
func (c *Configure) GetWorkspaceConfiguration() *public.WorkspaceConfiguration {
	return c.configureService.GetWorkspaceConfiguration()
}

// FUNCTION: Public Method
func (c *Configure) Log(level string, message string) {
	c.configureService.Log(level, message)
}
