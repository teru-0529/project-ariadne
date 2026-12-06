package config

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/teru-0529/project-ariadne/app/backend/adapter/persistence"
	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/factory"
	"github.com/teru-0529/project-ariadne/app/backend/service/public"
	"github.com/teru-0529/project-ariadne/app/backend/test/helper"
)

// SECTION: Config Test
func TestGetApplicationInfo(t *testing.T) {
	// TEST: Normal
	t.Run("Normal", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		workspaceRepository := persistence.NewWorkspaceRepository(appContext)
		schemaVersion := strconv.Itoa(workspaceRepository.GetSchemaVersion())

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
		if actual.SchemaVersion != schemaVersion {
			t.Errorf("SchemaVersion: got %q, want %q", actual.SchemaVersion, schemaVersion)
		}
	})
}

// SECTION: Config Test
func TestInitializeWorkspace(t *testing.T) {
	// TEST: Ready
	t.Run("Ready", func(t *testing.T) {
		// STEP: Arrange
		ariadneYAML := `
title: ARIADNE
schemaVersion: 0
elements: {}
services: []
`
		appContext := helper.NewTestAppContext(t, ariadneYAML)
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.Ready {
			t.Errorf("Status: got %q, want %q", actual.Status, public.Ready)
		}

		// NOTE: Message
		if actual.Message != "" {
			t.Errorf("Message: got %q, want empty string", actual.Message)
		}
	})

	// TEST: SetupRequired (Configuration Not Found)
	t.Run("SetupRequired_ConfigurationNotFound", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := filepath.Join(t.TempDir(), "user")
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		if actual.Message != "" {
			t.Errorf("Message: got %q, want empty string", actual.Message)
		}
	})

	// TEST: Error (Configuration Read Failure)
	t.Run("Error_ConfigurationReadFailure", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := t.TempDir()
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		// NOTE: Create a directory named configure.yaml to force a file read failure.
		if err := os.Mkdir(filepath.Join(userAreaPath, "configure.yaml"), 0700); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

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
		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (Configuration Invalid YAML)
	t.Run("Error_ConfigurationInvalidYAML", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := t.TempDir()
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		data := []byte("workspacePath: [invalid")
		if err := os.WriteFile(filepath.Join(userAreaPath, "configure.yaml"), data, 0600); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
		}
		// NOTE: The underlying YAML parsing error is not verified.

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (Empty Workspace Path)
	t.Run("Error_EmptyWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := t.TempDir()
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		data := []byte(`workspacePath: ""`)
		if err := os.WriteFile(filepath.Join(userAreaPath, "configure.yaml"), data, 0600); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (Relative Workspace Path)
	t.Run("Error_RelativeWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := t.TempDir()
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		data := []byte(`workspacePath: "workspace"`)
		if err := os.WriteFile(filepath.Join(userAreaPath, "configure.yaml"), data, 0600); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: SetupRequired (Ariadne Not Found)
	t.Run("SetupRequired_AriadneNotFound", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := t.TempDir()
		if err := appContext.CreateConfiguration(workspacePath); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlが存在しません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: SetupRequired (Ariadne Read Failure)
	t.Run("SetupRequired_AriadneReadFailure", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := t.TempDir()
		if err := appContext.CreateConfiguration(workspacePath); err != nil {
			t.Fatal(err)
		}
		// NOTE: Create a directory named ariadne.yaml to force a file creation failure.
		if err := os.Mkdir(filepath.Join(workspacePath, "ariadne.yaml"), 0700); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		if actual.Message != "ariadne.yamlを読み込めません。" {
			t.Errorf("Message: got %q, want %q", actual.Message, "ariadne.yamlを読み込めません。")
		}
	})

	// TEST: SetupRequired (Ariadne Invalid YAML)
	t.Run("SetupRequired_AriadneInvalidYAML", func(t *testing.T) {
		// STEP: Arrange
		ariadneYAML := `title: [`
		appContext := helper.NewTestAppContext(t, ariadneYAML)
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのデータ内容が不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: SetupRequired (Ariadne Invalid Structure)
	t.Run("SetupRequired_AriadneInvalidStructure", func(t *testing.T) {
		// STEP: Arrange
		ariadneYAML := `
title: ARIADNE
schemaVersion: 0
services: []
`
		appContext := helper.NewTestAppContext(t, ariadneYAML)
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのデータ内容が不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: SetupRequired (Ariadne Unsupported Schema Version)
	t.Run("SetupRequired_AriadneUnsupportedSchemaVersion", func(t *testing.T) {
		// STEP: Arrange
		ariadneYAML := `
title: ARIADNE
schemaVersion: 1
elements: {}
services: []
`
		appContext := helper.NewTestAppContext(t, ariadneYAML)
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのSchema Versionに対応していません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: SetupRequired (Ariadne Invalid Data)
	t.Run("SetupRequired_AriadneInvalidData", func(t *testing.T) {
		// STEP: Arrange
		ariadneYAML := `
title: ARIADNE
schemaVersion: 0
elements: {}
services:
  - id: Service01
    name: Sample Service
    db: {}
    api: {}
`
		appContext := helper.NewTestAppContext(t, ariadneYAML)
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.InitializeWorkspace()

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのデータ内容が不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})
}

// SECTION: Config Test
func TestCreateWorkspace(t *testing.T) {
	// TEST: Ready (New Configuration)
	t.Run("Ready_NewConfiguration", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := filepath.Join(t.TempDir(), "user")
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		configureService := factory.CreateConfigureService(appContext)

		workspacePath := t.TempDir()

		// STEP: Act
		actual, err := configureService.CreateWorkspace(workspacePath)

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.Ready {
			t.Errorf("Status: got %q, want %q", actual.Status, public.Ready)
		}

		// NOTE: Message
		if actual.Message != "" {
			t.Errorf("Message: got %q, want empty string", actual.Message)
		}
	})

	// TEST: Ready (Overwrite Configuration)
	t.Run("Ready_OverwriteConfiguration", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := t.TempDir()
		if err := appContext.CreateConfiguration(workspacePath); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		newWorkspacePath := t.TempDir()

		// STEP: Act
		actual, err := configureService.CreateWorkspace(newWorkspacePath)

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.Ready {
			t.Errorf("Status: got %q, want %q", actual.Status, public.Ready)
		}

		// NOTE: Message
		if actual.Message != "" {
			t.Errorf("Message: got %q, want empty string", actual.Message)
		}
	})

	// TEST: Error (Empty Workspace Path)
	t.Run("Error_EmptyWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.CreateWorkspace("")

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (Relative Workspace Path)
	t.Run("Error_RelativeWorkspacePath", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.CreateWorkspace("workspace")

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (User Area Creation Failure)
	t.Run("Error_UserAreaCreationFailure", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := filepath.Join(t.TempDir(), "user")
		// NOTE: Create a file named user to force a directory creation failure.
		if err := os.WriteFile(userAreaPath, []byte{}, 0600); err != nil {
			t.Fatal(err)
		}
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		configureService := factory.CreateConfigureService(appContext)

		workspacePath := t.TempDir()

		// STEP: Act
		actual, err := configureService.CreateWorkspace(workspacePath)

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (Configuration Save Failure)
	t.Run("Error_ConfigurationSaveFailure", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := t.TempDir()
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		// NOTE: Create a directory named configure.yaml to force a file creation failure.
		if err := os.Mkdir(filepath.Join(userAreaPath, "configure.yaml"), 0700); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		workspacePath := t.TempDir()

		// STEP: Act
		actual, err := configureService.CreateWorkspace(workspacePath)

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: SetupRequired (Ariadne Already Exists)
	t.Run("SetupRequired_AriadneAlreadyExists", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := t.TempDir()
		if err := os.WriteFile(filepath.Join(workspacePath, "ariadne.yaml"), []byte{}, 0600); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.CreateWorkspace(workspacePath)

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlが既に存在します。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: SetupRequired (Workspace Not Found)
	t.Run("SetupRequired_WorkspaceNotFound", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := filepath.Join(t.TempDir(), "workspace")
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.CreateWorkspace(workspacePath)

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "選択したフォルダにariadne.yamlを作成できません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: SetupRequired (Ariadne Create Failure)
	t.Run("SetupRequired_AriadneCreateFailure", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := t.TempDir()
		// NOTE: Create a directory named ariadne.yaml to force a file creation failure.
		if err := os.Mkdir(filepath.Join(workspacePath, "ariadne.yaml"), 0700); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.CreateWorkspace(workspacePath)

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.SetupRequired {
			t.Errorf("Status: got %q, want %q", actual.Status, public.SetupRequired)
		}

		// NOTE: Message
		expectedMessage := "選択したフォルダにariadne.yamlを作成できません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})
}

// SECTION: Config Test
func TestOpenWorkspace(t *testing.T) {
	// TEST: Ready (Existing)
	t.Run("Ready_Existing", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := t.TempDir()
		ariadneYAML := `
title: ARIADNE
schemaVersion: 0
elements: {}
services: []
`
		ariadneFilePath := filepath.Join(workspacePath, "ariadne.yaml")
		if err := os.WriteFile(ariadneFilePath, []byte(ariadneYAML), 0600); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.OpenWorkspace(ariadneFilePath)

		// STEP: Assert
		// NOTE: Error
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.Ready {
			t.Errorf("Status: got %q, want %q", actual.Status, public.Ready)
		}

		// NOTE: Message
		if actual.Message != "" {
			t.Errorf("Message: got %q, want empty string", actual.Message)
		}
	})

	// TEST: Error (Empty Ariadne File Path)
	t.Run("Error_EmptyAriadneFilePath", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.OpenWorkspace("")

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (Relative Ariadne File Path)
	t.Run("Error_RelativeAriadneFilePath", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		// STEP: Act
		actual, err := configureService.OpenWorkspace("ariadne.yaml")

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})

	// TEST: Error (Invalid Ariadne File Name)
	t.Run("Error_InvalidAriadneFileName", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		ariadneFilePath := filepath.Join(t.TempDir(), "invalid.yaml")

		// STEP: Act
		actual, err := configureService.OpenWorkspace(ariadneFilePath)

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

		// NOTE: Initialization result
		if actual != nil {
			t.Errorf("WorkspaceInitializationResult must be nil")
		}
	})
}

// SECTION: Config Test
func TestGetWorkspaceConfiguration(t *testing.T) {
	// TEST: Normal
	t.Run("Normal", func(t *testing.T) {
		// STEP: Arrange
		ariadneYAML := `
title: ARIADNE
schemaVersion: 0
elements: {}
services: []
`
		appContext := helper.NewTestAppContext(t, ariadneYAML)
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
