package service

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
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
func (s *ConfigureService) GetContext() *public.Context {
	ariadneStatus, repositoryInfo := s.appContext.GetAriadneStatus()

	context := &public.Context{
		WorkspacePath:    s.appContext.GetWorkspacePath(),
		DefaultServiceID: s.appContext.GetDefaultServiceID(),
		ManagementStatus: public.ManagementStatus(ariadneStatus),
		RepositoryPath:   "",
		ReferenceType:    public.ReferenceNotApplicable,
		ReferenceNames:   "",
		ChangeStatus:     public.ChangeNotApplicable,
		ActiveServiceID:  s.appContext.GetActiveServiceID(),
	}

	if ariadneStatus == appbase.Managed {
		context.RepositoryPath = repositoryInfo.RepositoryPath
		context.ChangeStatus = public.ChangeStatus(repositoryInfo.ChangeStatus)

		if repositoryInfo.Reference != nil {
			context.ReferenceType = public.ReferenceType(repositoryInfo.Reference.Type)
			context.ReferenceNames = strings.Join(repositoryInfo.Reference.Names, ", ")
		} else {
			context.ReferenceType = public.ReferenceUnknown
		}
	}

	return context
}

// FUNCTION: Public Method
func (s *ConfigureService) RefreshAriadneStatus() {
	s.appContext.RefreshAriadneStatus()
}

// FUNCTION: Public Method
func (s *ConfigureService) InitializeWorkspace() error {
	err := s.appContext.LoadConfiguration()

	if err == nil {
		err = s.workspaceRepository.LoadAriadne()
	}

	if err == nil {
		err = s.ResolveActiveService()
	}

	if err == nil {
		appbase.Info(s.appContext, "Workspace initialized: "+s.appContext.GetWorkspacePath())
	}

	return err
}

// FUNCTION: Public Method
func (s *ConfigureService) CreateWorkspace(workspacePath string) error {
	err := s.appContext.SetWorkspacePath(workspacePath)

	if err == nil {
		err = s.workspaceRepository.CreateAriadne()
	}

	if err == nil {
		err = s.appContext.InitializeConfiguration()
	}

	if err == nil {
		err = s.ResolveActiveService()
	}

	if err == nil {
		appbase.Info(s.appContext, "Workspace created: "+s.appContext.GetWorkspacePath())
	}

	return err
}

// FUNCTION: Public Method
func (s *ConfigureService) OpenWorkspace(ariadneFilePath string) error {
	var err error

	if filepath.Base(ariadneFilePath) != "ariadne.yaml" {
		err = fmt.Errorf("%w: invalid ariadne file name", appbase.ErrUnexpectedError)
	}

	if err == nil {
		err = s.appContext.SetWorkspacePath(filepath.Dir(ariadneFilePath))
	}

	if err == nil {
		err = s.workspaceRepository.LoadAriadne()
	}

	if err == nil {
		err = s.appContext.InitializeConfiguration()
	}

	if err == nil {
		err = s.ResolveActiveService()
	}

	if err == nil {
		appbase.Info(s.appContext, "Workspace opened: "+s.appContext.GetWorkspacePath())
	}

	return err
}

// FUNCTION: Public Method
func (s *ConfigureService) ResetAriadne() error {
	err := s.workspaceRepository.ResetAriadne()

	if err == nil {
		err = s.appContext.SetDefaultServiceID("")
	}

	if err == nil {
		err = s.ResolveActiveService()
	}

	if err == nil {
		appbase.Info(s.appContext, "Design data reset: "+s.appContext.GetWorkspacePath())
	}

	return err
}

// FUNCTION: Public Method
func (s *ConfigureService) ResetWorkspace() error {
	err := s.appContext.DeleteConfiguration()

	if err == nil {
		appbase.Info(s.appContext, "Workspace reset: "+s.appContext.GetWorkspacePath())
	}

	return err
}

// FUNCTION: Public Method
func (s *ConfigureService) SelectActiveService(serviceID string) {
	s.appContext.SetActiveServiceID(serviceID)
}

// FUNCTION: Public Method
func (s *ConfigureService) ResolveActiveService() error {
	services, err := s.workspaceRepository.GetServices(port.WithoutHashCheck)
	if err != nil {
		return err
	}

	serviceList := services.List()
	activeServiceID := ""

	// FUTURE: Consider the default service when resolving the active service.
	if len(serviceList) > 0 {
		activeServiceID = serviceList[0].ID()
	}

	s.appContext.SetActiveServiceID(activeServiceID)

	return nil
}

// FUNCTION: Public Method
func (s *ConfigureService) SetDefaultService(serviceID string) error {
	if err := s.appContext.SetDefaultServiceID(serviceID); err != nil {
		return err
	}

	if serviceID == "" {
		appbase.Info(s.appContext, "Default service cleared.")
	} else {
		appbase.Info(s.appContext, "Default service changed: "+serviceID)
	}

	return nil
}

// FUNCTION: Public Method
func (s *ConfigureService) Log(level string, message string) {
	appbase.FrontendLog(s.appContext, level, message)
}
