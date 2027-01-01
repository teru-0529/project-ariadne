package wails

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/service"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
	"github.com/wailsapp/wails/v3/pkg/application"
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
func (c *Configure) GetContext() *public.Context {
	return c.configureService.GetContext()
}

// FUNCTION: Public Method
func (c *Configure) RefreshAriadneStatus() {
	c.configureService.RefreshAriadneStatus()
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
func (c *Configure) ReloadAriadne() error {
	// TODO: Delegate to ConfigureService.ReloadAriadne() and handle errors.
	appbase.Info(c.appContext, "ReloadAriadne called.")
	return nil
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
	err := c.configureService.ResetWorkspace()
	if err != nil {
		return handleError(c.appContext, err)
	}

	executable, err := os.Executable()
	if err != nil {
		c.handleRestartError(err)
		return nil
	}

	pid := os.Getpid()

	cmd := exec.Command(executable, "--restart-from", strconv.Itoa(pid))

	if err := cmd.Start(); err != nil {
		c.handleRestartError(err)
		return nil
	}

	// NOTE: Grant foreground permission to the restarted process.
	allowSetForegroundWindow := syscall.NewLazyDLL("user32.dll").
		NewProc("AllowSetForegroundWindow")

	result, _, callErr := allowSetForegroundWindow.Call(
		uintptr(cmd.Process.Pid),
	)

	if result == 0 {
		appbase.Warn(c.appContext, fmt.Sprintf("AllowSetForegroundWindow failed: %v", callErr))
	}

	application.Get().Quit()

	return nil
}

// FUNCTION: Public Method
func (c *Configure) SelectActiveService(serviceID string) {
	c.configureService.SelectActiveService(serviceID)
}

// FUNCTION: Public Method
func (c *Configure) ResolveActiveService() {
	c.configureService.ResolveActiveService()
}

// FUNCTION: Public Method
func (c *Configure) SetDefaultService(serviceID string) error {
	err := c.configureService.SetDefaultService(serviceID)
	if err != nil {
		return handleError(c.appContext, err)
	}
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

// FUNCTION: Private Method
func (c *Configure) handleRestartError(err error) {
	appbase.Warn(c.appContext, fmt.Sprintf("Application restart failed: %v", err))

	application.Get().Dialog.Error().
		SetTitle("ARIADNE").
		SetMessage("アプリケーションを再起動できませんでした。").
		Show()

	application.Get().Quit()
}
