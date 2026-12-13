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
func (c *Configure) GetWorkspaceConfiguration() *public.WorkspaceConfiguration {
	return c.configureService.GetWorkspaceConfiguration()
}

// FUNCTION: Public Method
func (c *Configure) InitializeWorkspace() (*public.WorkspaceInitializationResult, error) {
	err := c.configureService.InitializeWorkspace()
	return c.toInitializationResult(err)
}

// FUNCTION: Public Method
func (c *Configure) CreateWorkspace(workspacePath string) (*public.WorkspaceInitializationResult, error) {
	err := c.configureService.CreateWorkspace(workspacePath)
	return c.toInitializationResult(err)
}

// FUNCTION: Public Method
func (c *Configure) OpenWorkspace(ariadneFilePath string) (*public.WorkspaceInitializationResult, error) {
	err := c.configureService.OpenWorkspace(ariadneFilePath)
	return c.toInitializationResult(err)
}

// FUNCTION: Public Method
func (c *Configure) ResetAriadne() error {
	err := c.configureService.ResetAriadne()
	if err != nil {
		return handleError(c.appContext, err)
	}
	return nil
}

// FUNCTION: Public Method
func (c *Configure) ResetWorkspace() error {
	// TODO: Implement Reset Workspace in I11.
	return nil
}

// FUNCTION: Public Method
func (c *Configure) Log(level string, message string) {
	c.configureService.Log(level, message)
}

// FUNCTION: Private Method
func (c *Configure) toInitializationResult(err error) (*public.WorkspaceInitializationResult, error) {
	// NOTE: Workspace initialization succeeded.
	if err == nil {
		return &public.WorkspaceInitializationResult{
			Status: public.Ready,
		}, nil
	}

	resolvedError := appbase.ResolveError(err)

	// NOTE: Workspace configuration is not yet available.
	if resolvedError == appbase.ErrConfigurationNotFound {
		return &public.WorkspaceInitializationResult{
			Status: public.SetupRequired,
		}, nil
	}

	// NOTE: Recoverable errors require Workspace setup.
	_, isUnsupportedSchemaVersion := resolvedError.(*appbase.UnsupportedSchemaVersionError)

	switch {
	case resolvedError == appbase.ErrFileNotFound,
		resolvedError == appbase.ErrFileAlreadyExists,
		resolvedError == appbase.ErrReadFailure,
		resolvedError == appbase.ErrWriteFailure,
		resolvedError == appbase.ErrInvalidData,
		isUnsupportedSchemaVersion:

		appbase.Warn(c.appContext, err.Error())

		return &public.WorkspaceInitializationResult{
			Status:  public.SetupRequired,
			Message: toErrorMessage(err),
		}, nil
	}

	// NOTE: Unexpected errors are returned as BackendError.
	return nil, handleError(c.appContext, err)
}
