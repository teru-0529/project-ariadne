package service

import (
	"fmt"
	"path/filepath"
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
func (s *ConfigureService) GetWorkspaceConfiguration() *public.WorkspaceConfiguration {
	return &public.WorkspaceConfiguration{
		WorkspacePath: s.appContext.GetWorkspacePath(),
	}
}

// FUNCTION: Public Method
func (s *ConfigureService) InitializeWorkspace() (*public.WorkspaceInitializationResult, error) {
	err := s.appContext.LoadConfiguration()

	if err == nil {
		err = s.workspaceRepository.LoadAriadne()
	}

	if err == nil {
		appbase.Info(s.appContext, "Workspace initialized: "+s.appContext.GetWorkspacePath())
	}

	return s.toInitializationResult(err)
}

// FUNCTION: Public Method
func (s *ConfigureService) CreateWorkspace(workspacePath string) (*public.WorkspaceInitializationResult, error) {
	err := s.appContext.CreateConfiguration(workspacePath)

	if err == nil {
		err = s.appContext.LoadConfiguration()
	}

	if err == nil {
		err = s.workspaceRepository.CreateAriadne()
	}

	if err == nil {
		err = s.workspaceRepository.LoadAriadne()
	}

	if err == nil {
		appbase.Info(s.appContext, "Workspace created: "+s.appContext.GetWorkspacePath())
	}

	return s.toInitializationResult(err)
}

// FUNCTION: Public Method
func (s *ConfigureService) OpenWorkspace(ariadneFilePath string) (*public.WorkspaceInitializationResult, error) {
	var err error

	if filepath.Base(ariadneFilePath) != "ariadne.yaml" {
		err = fmt.Errorf("%w: invalid ariadne file name", appbase.ErrUnexpectedError)
	}

	if err == nil {
		err = s.appContext.CreateConfiguration(filepath.Dir(ariadneFilePath))
	}

	if err == nil {
		err = s.appContext.LoadConfiguration()
	}

	if err == nil {
		err = s.workspaceRepository.LoadAriadne()
	}

	if err == nil {
		appbase.Info(s.appContext, "Workspace opened: "+s.appContext.GetWorkspacePath())
	}

	return s.toInitializationResult(err)
}

// FUNCTION: Private Method
func (s *ConfigureService) toInitializationResult(err error) (*public.WorkspaceInitializationResult, error) {
	if err == nil {
		return &public.WorkspaceInitializationResult{
			Status: public.Ready,
		}, nil
	}

	resolvedError := appbase.ResolveError(err)

	if resolvedError == appbase.ErrConfigurationNotFound {
		return &public.WorkspaceInitializationResult{
			Status: public.SetupRequired,
		}, nil
	}

	var message string

	// NOTE: Errors converted to initialization results are logged here.
	// Propagated errors are logged at the application boundary.
	_, isUnsupportedSchemaVersion := resolvedError.(*appbase.UnsupportedSchemaVersionError)

	switch {
	case resolvedError == appbase.ErrFileNotFound:
		message = "ariadne.yamlが存在しません。"
	case resolvedError == appbase.ErrFileAlreadyExists:
		message = "ariadne.yamlが既に存在します。"
	case resolvedError == appbase.ErrWriteFailure:
		message = "選択したフォルダにariadne.yamlを作成できません。"
	case resolvedError == appbase.ErrReadFailure:
		message = "ariadne.yamlを読み込めません。"
	case resolvedError == appbase.ErrInvalidData:
		message = "ariadne.yamlのデータ内容が不正です。"
	case isUnsupportedSchemaVersion:
		message = "ariadne.yamlのSchema Versionに対応していません。"
	default:
		return nil, err
	}

	appbase.Warn(s.appContext, err.Error())
	return &public.WorkspaceInitializationResult{
		Status:  public.SetupRequired,
		Message: message,
	}, nil
}

// FUNCTION: Public Method
func (s *ConfigureService) Log(level string, message string) {
	appbase.FrontendLog(s.appContext, level, message)
}
