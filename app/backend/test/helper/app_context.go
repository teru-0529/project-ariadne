package helper

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/factory"
)

// SECTION: Test Helper

// FUNCTION: Public Function
func NewTestAppContext(t *testing.T, testDataPath string) *appbase.AppContext {
	t.Helper()

	// STEP: Load test data
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve test data directory")
	}
	path := filepath.Join(filepath.Dir(filename), "..", "testdata", testDataPath)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read test data: %v", err)
	}

	// STEP: Prepare file system
	rootPath := NewTestFileSystem(t).
		AddCorrectConfigure().
		AddAriadne(string(data)).
		RootPath()

	// STEP: Create AppContext
	t.Setenv("ARIADNE_DEV_USER_AREA", filepath.Join(rootPath, "user"))
	appContext, err := appbase.NewAppContext()
	if err != nil {
		t.Fatalf("failed to create AppContext: %v", err)
	}

	// STEP: Initialize workspace
	configureService := factory.CreateConfigureService(appContext)
	if err := configureService.InitializeWorkspace(); err != nil {
		t.Fatalf("failed to initialize workspace: %v", err)
	}

	return appContext
}
