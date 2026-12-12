package helper

import (
	"testing"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/factory"
	"github.com/teru-0529/project-ariadne/app/backend/service"
)

// SECTION: Test Helper

// FUNCTION: Public Function
func NewTestConfigureService(t *testing.T, userAreaPath string) *service.ConfigureService {
	t.Helper()
	t.Setenv("ARIADNE_DEV_USER_AREA", userAreaPath)

	appContext, err := appbase.NewAppContext()
	if err != nil {
		t.Fatalf("failed to create AppContext: %v", err)
	}

	return factory.CreateConfigureService(appContext)
}
