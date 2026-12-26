package wails

import (
	"fmt"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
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
	// TODO: Delegate service creation to the application service.
	appbase.Info(s.appContext, fmt.Sprintf("CreateService: %+v", request))
	return nil
}

// FUNCTION: Public Method
func (s *ServiceManagement) EditService(request public.EditServiceRequest) error {
	// TODO: Delegate service editing to the application service.
	appbase.Info(s.appContext, fmt.Sprintf("EditService: %+v", request))
	return nil
}

// FUNCTION: Public Method
func (s *ServiceManagement) DeleteService(request public.DeleteServiceRequest) error {
	// TODO: Delegate service deletion to the application service.
	appbase.Info(s.appContext, fmt.Sprintf("DeleteService: %+v", request))
	return nil
}
