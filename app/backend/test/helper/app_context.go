package helper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
)

// SECTION: Test Helper

// FUNCTION: Public Function
func NewTestAppContextWithUserArea(t *testing.T, userAreaPath string) *appbase.AppContext {
	t.Helper()
	t.Setenv("ARIADNE_DEV_USER_AREA", userAreaPath)

	appContext, err := appbase.NewAppContext()
	if err != nil {
		t.Fatal(err)
	}

	return appContext
}

// FUNCTION: Public Function
func NewTestAppContext(t *testing.T, ariadneYAML string) *appbase.AppContext {
	t.Helper()

	userAreaPath := t.TempDir()
	workspacePath := t.TempDir()

	appContext := NewTestAppContextWithUserArea(t, userAreaPath)

	if err := appContext.CreateConfiguration(workspacePath); err != nil {
		t.Fatal(err)
	}

	if err := appContext.LoadConfiguration(); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(workspacePath, "ariadne.yaml"), []byte(ariadneYAML), 0600); err != nil {
		t.Fatal(err)
	}

	return appContext
}
