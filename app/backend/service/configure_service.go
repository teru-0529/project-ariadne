package service

import (
	"errors"
	"fmt"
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

	return s.validateWorkspace()
}

// FUNCTION: Public Method
func (s *ConfigureService) InitializeWorkspaceWithSetup(request public.WorkspaceSetupRequest) (*public.WorkspaceInitializationResult, error) {
	workspacePath := request.Path

	switch request.Mode {
	case public.New:
		if err := s.workspaceRepository.CreateAriadne(workspacePath); err != nil {
			if errors.Is(err, appbase.ErrWriteFailure) {
				// FUTURE: Log the error.
				return &public.WorkspaceInitializationResult{
					Status:  public.InvalidConfiguration,
					Message: "ariadne.yamlを作成できません。",
				}, nil
			}

			if errors.Is(err, appbase.ErrUnexpectedError) {
				return nil, err
			}

			return nil, fmt.Errorf("%w: %w", appbase.ErrUnexpectedError, err)
		}
	case public.Existing:
		// NOTE: Use the existing ariadne.yaml without creating a new one.
	default:
		return nil, fmt.Errorf("%w: invalid workspace setup mode: %s", appbase.ErrUnexpectedError, request.Mode)
	}

	if err := s.appContext.CreateConfiguration(workspacePath); err != nil {
		if errors.Is(err, appbase.ErrUnexpectedError) {
			return nil, err
		}

		return nil, fmt.Errorf("%w: %w", appbase.ErrUnexpectedError, err)
	}

	return s.validateWorkspace()
}

// FUNCTION: Public Method
func (s *ConfigureService) GetWorkspaceConfiguration() *public.WorkspaceConfiguration {
	return &public.WorkspaceConfiguration{
		WorkspacePath: s.appContext.GetWorkspacePath(),
	}
}

// FUNCTION: Private Method
func (s *ConfigureService) validateWorkspace() (*public.WorkspaceInitializationResult, error) {
	err := s.workspaceRepository.ValidateAriadne()
	if err == nil {
		return &public.WorkspaceInitializationResult{
			Status: public.Ready,
		}, nil
	}

	var message string
	var unsupportedSchemaVersionError *appbase.UnsupportedSchemaVersionError

	// NOTE: Errors converted to initialization results are logged here.
	// Propagated errors are logged at the application boundary.
	switch {
	case errors.Is(err, appbase.ErrFileNotFound):
		message = "ariadne.yamlが存在しません。"
	case errors.Is(err, appbase.ErrReadFailure):
		message = "ariadne.yamlを読み込めません。"
	case errors.Is(err, appbase.ErrInvalidData):
		message = "ariadne.yamlのデータ内容が不正です。"
	case errors.As(err, &unsupportedSchemaVersionError):
		message = "ariadne.yamlのSchema Versionに対応していません。"
	case errors.Is(err, appbase.ErrUnexpectedError):
		return nil, err
	default:
		return nil, fmt.Errorf("%w: %w", appbase.ErrUnexpectedError, err)
	}

	// FUTURE: Log the error.
	return &public.WorkspaceInitializationResult{
		Status:  public.InvalidConfiguration,
		Message: message,
	}, nil
}
