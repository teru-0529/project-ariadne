package service

import "github.com/teru-0529/project-ariadne/app/backend/appbase"

// SECTION: Application Service

// TYPE:
type ServiceManagementService struct {
	appContext *appbase.AppContext
}

// FUNCTION: Constructor
func NewServiceManagementService(appContext *appbase.AppContext) *ServiceManagementService {
	return &ServiceManagementService{
		appContext: appContext,
	}
}
