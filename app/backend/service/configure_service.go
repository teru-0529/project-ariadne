package service

import (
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
		SchemaVersion: schemaVersion,
	}
}

// FUNCTION: Public Method
func (s *ConfigureService) InitializeWorkspace() (*public.WorkspaceInitializationResult, error) {
	// TODO: Implement workspace initialization.
	return nil, nil
}

// FUNCTION: Public Method
func (s *ConfigureService) InitializeWorkspaceWithSetup(request public.WorkspaceSetupRequest) (*public.WorkspaceInitializationResult, error) {
	// TODO: Implement workspace setup and initialization.
	return nil, nil
}

// FUNCTION: Public Method
func (s *ConfigureService) GetWorkspaceConfiguration() *public.WorkspaceConfiguration {
	// TODO: Implement workspace configuration retrieval.
	return nil
}
