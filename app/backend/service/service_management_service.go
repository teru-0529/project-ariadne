package service

import (
	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/model"
	"github.com/teru-0529/project-ariadne/app/backend/service/port"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Application Service

// TYPE:
type ServiceManagementService struct {
	appContext          *appbase.AppContext
	workspaceRepository port.WorkspaceRepository
}

// FUNCTION: Constructor
func NewServiceManagementService(
	appContext *appbase.AppContext,
	workspaceRepository port.WorkspaceRepository,
) *ServiceManagementService {
	return &ServiceManagementService{
		appContext:          appContext,
		workspaceRepository: workspaceRepository,
	}
}

// FUNCTION: Public Method
func (s *ServiceManagementService) GetServices() ([]public.Service, error) {
	services, err := s.workspaceRepository.GetServices(port.WithoutHashCheck)
	if err != nil {
		return nil, err
	}

	items := services.List()
	result := make([]public.Service, 0, len(items))
	for _, item := range items {
		result = append(result, public.Service{
			ID:   item.ID(),
			Name: item.Name(),
		})
	}

	return result, nil
}

// FUNCTION: Public Method
func (s *ServiceManagementService) UpdateServices(changes []model.ServicesChange) error {
	services, err := s.workspaceRepository.GetServices(port.WithHashCheck)
	if err != nil {
		return err
	}

	edit := services.Edit()

	// TODO: Remove the temporary logging callback.
	edit.SetLog(func(message string) {
		appbase.Info(s.appContext, message)
	})

	if err := edit.Apply(changes); err != nil {
		return err
	}

	// TODO: Build the updated services.
	// TODO: Save the updated services through the workspace repository.

	return nil
}
