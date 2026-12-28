package wails

import (
	"fmt"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/model"
	"github.com/teru-0529/project-ariadne/app/backend/service"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
)

// SECTION: Wails Boundary

// TYPE:
type ServiceManagement struct {
	appContext               *appbase.AppContext
	serviceManagementService *service.ServiceManagementService
}

// FUNCTION: Constructor
func NewServiceManagement(
	appContext *appbase.AppContext,
	serviceManagementService *service.ServiceManagementService,
) *ServiceManagement {
	return &ServiceManagement{
		appContext:               appContext,
		serviceManagementService: serviceManagementService,
	}
}

// FUNCTION: Public Method
func (s *ServiceManagement) GetServices() ([]public.Service, error) {
	services, err := s.serviceManagementService.GetServices()
	if err != nil {
		return nil, handleError(s.appContext, err)
	}
	return services, nil
}

// FUNCTION: Public Method
func (s *ServiceManagement) CreateService(request public.CreateServiceRequest) error {
	changes := []model.ServicesChange{
		model.NewAddServiceChange(request.ID, request.Name),
	}

	if err := s.serviceManagementService.UpdateServices(changes); err != nil {
		return handleError(s.appContext, err)
	}

	appbase.Info(s.appContext, fmt.Sprintf("Service created: ID=%s", request.ID))
	return nil
}

// FUNCTION: Public Method
func (s *ServiceManagement) EditService(request public.EditServiceRequest) error {
	changes, err := convertServiceChanges(request)
	if err != nil {
		return handleError(s.appContext, err)
	}

	if err := s.serviceManagementService.UpdateServices(changes); err != nil {
		return handleError(s.appContext, err)
	}

	appbase.Info(s.appContext, fmt.Sprintf("Service updated: ID=%s", request.ID))
	return nil
}

// FUNCTION: Public Method
func (s *ServiceManagement) DeleteService(request public.DeleteServiceRequest) error {
	changes := []model.ServicesChange{
		model.NewDeleteServiceChange(request.ID),
	}

	if err := s.serviceManagementService.UpdateServices(changes); err != nil {
		return handleError(s.appContext, err)
	}

	appbase.Info(s.appContext, fmt.Sprintf("Service deleted: ID=%s", request.ID))
	return nil
}

// FUNCTION: Private Function
func convertServiceChanges(request public.EditServiceRequest) ([]model.ServicesChange, error) {
	changes := make([]model.ServicesChange, 0, len(request.Changes))

	for _, item := range request.Changes {
		var change model.ServicesChange
		var err error

		switch item.Type {
		case public.ServiceChangeName:
			change, err = model.NewServiceNameChange(request.ID, item.Value)
		default:
			return nil, fmt.Errorf(
				"%w: unknown service change type: %s",
				appbase.ErrUnexpectedError,
				item.Type,
			)
		}

		if err != nil {
			return nil, err
		}

		changes = append(changes, change)
	}

	return changes, nil
}
