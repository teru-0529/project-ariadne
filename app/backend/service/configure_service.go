package service

import (
	"errors"
	"strconv"
	"time"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/model"
	"github.com/teru-0529/project-ariadne/app/backend/service/port"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Application Service

// TYPE:
type ConfigureService struct {
	appContext          *appbase.AppContext
	workspaceRepository port.WorkspaceRepository
}

// FUNCTION: Constructor
func NewConfigureService(appContext *appbase.AppContext, workspaceRepository port.WorkspaceRepository) *ConfigureService {
	return &ConfigureService{
		appContext:          appContext,
		workspaceRepository: workspaceRepository,
	}
}

// FUNCTION: Public Method
func (s *ConfigureService) GetApplicationInfo() *public.ApplicationInfo {
	appVersion := model.GetAppVersion()
	schemaVersion := s.workspaceRepository.GetSchemaVersion()

	return &public.ApplicationInfo{
		AppVersion:    appVersion.AppVersion(),
		ReleaseDate:   appVersion.ReleaseDate().Format(time.DateOnly),
		SchemaVersion: strconv.Itoa(schemaVersion),
		Environment:   s.appContext.GetEnvironment(),
	}
}

// FUNCTION: Public Method
func (s *ConfigureService) InitializeWorkspace() (*public.WorkspaceInitializationResult, error) {
	if !s.appContext.HasConfiguration() {
		return &public.WorkspaceInitializationResult{
			Status: public.NotConfigured,
		}, nil
	}

	if message := s.appContext.LoadConfiguration(); message != nil {
		return &public.WorkspaceInitializationResult{
			Status:  public.InvalidConfiguration,
			Message: *message,
		}, nil
	}

	return &public.WorkspaceInitializationResult{
		Status: public.Ready,
	}, nil
}

// FUNCTION: Public Method
func (s *ConfigureService) InitializeWorkspaceWithSetup(request public.WorkspaceSetupRequest) (*public.WorkspaceInitializationResult, error) {
	var workspacePath string

	switch request.Mode {
	case public.New:
		// TODO: Use the requested workspace path and create a new workspace.
		workspacePath = `C:\workspace\ariadne-data`
	case public.Existing:
		// TODO: Support existing workspace setup.
		return nil, errors.New("Existing mode is not implemented")
	default:
		return nil, errors.New("invalid workspace setup mode")
	}

	// TODO: Load and validate the workspace.

	if err := s.appContext.CreateConfiguration(workspacePath); err != nil {
		return &public.WorkspaceInitializationResult{
			Status:  public.InvalidConfiguration,
			Message: "configure.yamlが保存できません。",
		}, nil
	}

	return &public.WorkspaceInitializationResult{
		Status: public.Ready,
	}, nil
}

// FUNCTION: Public Method
func (s *ConfigureService) GetWorkspaceConfiguration() *public.WorkspaceConfiguration {
	return &public.WorkspaceConfiguration{
		WorkspacePath: s.appContext.GetWorkspacePath(),
	}
}
