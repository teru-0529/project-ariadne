package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/factory"
	"github.com/teru-0529/project-ariadne/app/backend/test/helper"
)

// SECTION: Config Test
func TestGetApplicationInfo(t *testing.T) {
	// TEST: Normal
	t.Run("Normal", func(t *testing.T) {
		// STEP: Arrange
		configureService := helper.NewTestConfigureService(t, t.TempDir())

		// STEP: Act
		actual := configureService.GetApplicationInfo()

		// STEP: Assert
		// NOTE: Application information
		if actual == nil {
			t.Fatal("ApplicationInfo must not be nil")
		}

		// NOTE: App version
		expectedAppVersion := "0.0.0"
		if actual.AppVersion != expectedAppVersion {
			t.Errorf("AppVersion: got %q, want %q", actual.AppVersion, expectedAppVersion)
		}

		// NOTE: Release date
		expectedReleaseDate := "2026-01-01"
		if actual.ReleaseDate != expectedReleaseDate {
			t.Errorf("ReleaseDate: got %q, want %q", actual.ReleaseDate, expectedReleaseDate)
		}

		// NOTE: Schema version
		expectedSchemaVersion := "0"
		if actual.SchemaVersion != expectedSchemaVersion {
			t.Errorf("SchemaVersion: got %q, want %q", actual.SchemaVersion, expectedSchemaVersion)
		}
	})
}

// SECTION: Config Test
func TestInitializeWorkspace(t *testing.T) {
	// TEST: Normal
	t.Run("Normal", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			AddDefaultAriadne().
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}
	})

	// TEST: Error (Configuration Not Found)
	t.Run("Error_ConfigurationNotFound", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrConfigurationNotFound) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrConfigurationNotFound)
		}
	})

	// TEST: Error (Configuration Read Failure)
	t.Run("Error_ConfigurationReadFailure", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddUserDir("configure.yaml").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify that the original file operation error is preserved in the error chain.
		var pathError *os.PathError
		if !errors.As(err, &pathError) {
			t.Error("Error chain must contain *os.PathError")
		}
	})

	// TEST: Error (Configuration Invalid YAML)
	t.Run("Error_ConfigurationInvalidYAML", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddConfigure("workspacePath: [invalid").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: The underlying YAML parsing error is not verified.
	})

	// TEST: Error (Empty Workspace Path)
	t.Run("Error_EmptyWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddConfigure(`workspacePath: ""`).
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify the specific cause of the workspace path validation error.
		expectedMessage := "unexpected error: invalid workspace path"
		if err.Error() != expectedMessage {
			t.Errorf("Error message: got %q, want %q", err.Error(), expectedMessage)
		}
	})

	// TEST: Error (Relative Workspace Path)
	t.Run("Error_RelativeWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddConfigure(`workspacePath: "workspace"`).
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify the specific cause of the workspace path validation error.
		expectedMessage := "unexpected error: invalid workspace path"
		if err.Error() != expectedMessage {
			t.Errorf("Error message: got %q, want %q", err.Error(), expectedMessage)
		}
	})

	// TEST: Error (Ariadne Not Found)
	t.Run("Error_AriadneNotFound", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			AddRootDir("workspace").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrFileNotFound) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrFileNotFound)
		}
	})

	// TEST: Error (Ariadne Read Failure)
	t.Run("Error_AriadneReadFailure", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			AddWorkspaceDir("ariadne.yaml").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrReadFailure) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrReadFailure)
		}
	})

	// TEST: Error (Ariadne Invalid YAML)
	t.Run("Error_AriadneInvalidYAML", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			AddAriadne("title: [").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrInvalidData) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrInvalidData)
		}
	})

	// TEST: Error (Ariadne Invalid Structure)
	t.Run("Error_AriadneInvalidStructure", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			AddAriadne(`
title: ARIADNE
schemaVersion: 0
services: []
`).
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrInvalidData) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrInvalidData)
		}
	})

	// TEST: Error (Ariadne Unsupported Schema Version)
	t.Run("Error_AriadneUnsupportedSchemaVersion", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			AddAriadne(`
title: ARIADNE
schemaVersion: 1
elements: {}
services: []
`).
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		var versionError *appbase.UnsupportedSchemaVersionError
		if !errors.As(err, &versionError) {
			t.Error("Error chain must contain *appbase.UnsupportedSchemaVersionError")
		}
	})

	// TEST: Error (Ariadne Invalid Data)
	t.Run("Error_AriadneInvalidData", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			AddAriadne(`
title: ARIADNE
schemaVersion: 0
elements: {}
services:
  - id: Service01
    name: Sample Service
    db: {}
    api: {}
`).
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrInvalidData) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrInvalidData)
		}
	})
}

// SECTION: Config Test
func TestCreateWorkspace(t *testing.T) {
	// TEST: Normal (New Configuration)
	t.Run("Normal_NewConfiguration", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace(t.TempDir())

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}
	})

	// TEST: Normal (Overwrite Configuration)
	t.Run("Normal_OverwriteConfiguration", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddCorrectConfigure().
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace(t.TempDir())

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}
	})

	// TEST: Error (Empty Workspace Path)
	t.Run("Error_EmptyWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace("")

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify the specific cause of the workspace path validation error.
		expectedMessage := "unexpected error: invalid workspace path"
		if err.Error() != expectedMessage {
			t.Errorf("Error message: got %q, want %q", err.Error(), expectedMessage)
		}
	})

	// TEST: Error (Relative Workspace Path)
	t.Run("Error_RelativeWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace("workspace")

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify the specific cause of the workspace path validation error.
		expectedMessage := "unexpected error: invalid workspace path"
		if err.Error() != expectedMessage {
			t.Errorf("Error message: got %q, want %q", err.Error(), expectedMessage)
		}
	})

	// TEST: Error (User Area Creation Failure)
	t.Run("Error_UserAreaCreationFailure", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootFile("user").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace(t.TempDir())

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}

		// NOTE: Verify that the original file operation error is preserved in the error chain.
		var pathError *os.PathError
		if !errors.As(err, &pathError) {
			t.Error("Error chain must contain *os.PathError")
		}
	})

	// TEST: Error (Configuration Save Failure)
	t.Run("Error_ConfigurationSaveFailure", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddUserDir("configure.yaml").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace(t.TempDir())

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}

		// NOTE: Verify that the original file operation error is preserved in the error chain.
		var linkError *os.LinkError
		if !errors.As(err, &linkError) {
			t.Error("Error chain must contain *os.LinkError")
		}
	})

	// TEST: Error (Ariadne Already Exists)
	t.Run("Error_AriadneAlreadyExists", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			AddAriadne("").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace(filepath.Join(rootPath, "workspace"))

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrFileAlreadyExists) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrFileAlreadyExists)
		}
	})

	// TEST: Error (Workspace Not Found)
	t.Run("Error_WorkspaceNotFound", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace(filepath.Join(rootPath, "workspace"))

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrWriteFailure) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrWriteFailure)
		}
	})

	// TEST: Error (Ariadne Create Failure)
	t.Run("Error_AriadneCreateFailure", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			AddWorkspaceDir("ariadne.yaml").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.CreateWorkspace(filepath.Join(rootPath, "workspace"))

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrFileAlreadyExists) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrFileAlreadyExists)
		}
	})
}

// SECTION: Config Test
func TestOpenWorkspace(t *testing.T) {
	// TEST: Normal (Existing)
	t.Run("Normal_Existing", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			AddDefaultAriadne().
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.OpenWorkspace(filepath.Join(rootPath, "workspace", "ariadne.yaml"))

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}
	})

	// TEST: Error (Empty Ariadne File Path)
	t.Run("Error_EmptyAriadneFilePath", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.OpenWorkspace("")

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify the specific cause of the Ariadne file name validation error.
		expectedMessage := "unexpected error: invalid ariadne file name"
		if err.Error() != expectedMessage {
			t.Errorf("Error message: got %q, want %q", err.Error(), expectedMessage)
		}
	})

	// TEST: Error (Relative Ariadne File Path)
	t.Run("Error_RelativeAriadneFilePath", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.OpenWorkspace("ariadne.yaml")

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify the specific cause of the workspace path validation error.
		expectedMessage := "unexpected error: invalid workspace path"
		if err.Error() != expectedMessage {
			t.Errorf("Error message: got %q, want %q", err.Error(), expectedMessage)
		}
	})

	// TEST: Error (Invalid Ariadne File Name)
	t.Run("Error_InvalidAriadneFileName", func(t *testing.T) {
		// STEP: Arrange
		rootPath := helper.NewTestFileSystem(t).
			AddRootDir("user").
			RootPath()

		configureService := helper.NewTestConfigureService(t, filepath.Join(rootPath, "user"))

		// STEP: Act
		err := configureService.OpenWorkspace(filepath.Join(t.TempDir(), "invalid.yaml"))

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: Verify the specific cause of the Ariadne file name validation error.
		expectedMessage := "unexpected error: invalid ariadne file name"
		if err.Error() != expectedMessage {
			t.Errorf("Error message: got %q, want %q", err.Error(), expectedMessage)
		}
	})
}

// SECTION: Config Test
func TestGetWorkspaceConfiguration(t *testing.T) {
	// TEST: Normal
	t.Run("Normal", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContext(t, "initial.yaml")
		configureService := factory.CreateConfigureService(appContext)
		expectedWorkspacePath := appContext.GetWorkspacePath()

		// STEP: Act
		actual := configureService.GetWorkspaceConfiguration()

		// STEP: Assert
		// NOTE: Workspace configuration
		if actual == nil {
			t.Fatal("WorkspaceConfiguration must not be nil")
		}

		// NOTE: Workspace path
		if actual.WorkspacePath != expectedWorkspacePath {
			t.Errorf("WorkspacePath: got %q, want %q", actual.WorkspacePath, expectedWorkspacePath)
		}
	})
}
