package wails

import (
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
