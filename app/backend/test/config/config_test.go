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

	// TEST: NotConfigured (No User Area)
	t.Run("NotConfigured_NoUserArea", func(t *testing.T) {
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
		if actual.Status != public.NotConfigured {
			t.Errorf("Status: got %q, want %q", actual.Status, public.NotConfigured)
		}

		// NOTE: Message
		if actual.Message != "" {
			t.Errorf("Message: got %q, want empty string", actual.Message)
		}
	})

	// TEST: NotConfigured (Directory)
	t.Run("NotConfigured_Directory", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := t.TempDir()
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		if err := os.Mkdir(filepath.Join(userAreaPath, "configure.yaml"), 0700); err != nil {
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
		if actual.Status != public.NotConfigured {
			t.Errorf("Status: got %q, want %q", actual.Status, public.NotConfigured)
		}

		// NOTE: Message
		if actual.Message != "" {
			t.Errorf("Message: got %q, want empty string", actual.Message)
		}
	})

	// TEST: InvalidConfiguration (Invalid YAML)
	t.Run("InvalidConfiguration_InvalidYAML", func(t *testing.T) {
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
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "configure.yamlが読み込めません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Empty Workspace Path)
	t.Run("InvalidConfiguration_EmptyWorkspacePath", func(t *testing.T) {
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
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "WorkspacePathが不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Relative Workspace Path)
	t.Run("InvalidConfiguration_RelativeWorkspacePath", func(t *testing.T) {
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
		if err != nil {
			t.Fatal(err)
		}

		// NOTE: Initialization result
		if actual == nil {
			t.Fatal("WorkspaceInitializationResult must not be nil")
		}

		// NOTE: Status
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "WorkspacePathが不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Ariadne Not Found)
	t.Run("InvalidConfiguration_AriadneNotFound", func(t *testing.T) {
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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlが存在しません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Ariadne Invalid YAML)
	t.Run("InvalidConfiguration_AriadneInvalidYAML", func(t *testing.T) {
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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのデータ内容が不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Ariadne Invalid Structure)
	t.Run("InvalidConfiguration_AriadneInvalidStructure", func(t *testing.T) {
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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのデータ内容が不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Ariadne Invalid Title)
	t.Run("InvalidConfiguration_AriadneInvalidTitle", func(t *testing.T) {
		// STEP: Arrange
		ariadneYAML := `
title: INVALID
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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのデータ内容が不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Ariadne Unsupported Schema Version)
	t.Run("InvalidConfiguration_AriadneUnsupportedSchemaVersion", func(t *testing.T) {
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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのSchema Versionに対応していません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Ariadne Invalid Data)
	t.Run("InvalidConfiguration_AriadneInvalidData", func(t *testing.T) {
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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlのデータ内容が不正です。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})
}

// SECTION: Config Test
func TestInitializeWorkspaceWithSetup(t *testing.T) {
	// TEST: Ready (New Configuration)
	t.Run("Ready_NewConfiguration", func(t *testing.T) {
		// STEP: Arrange
		userAreaPath := filepath.Join(t.TempDir(), "user")
		appContext := helper.NewTestAppContextWithUserArea(t, userAreaPath)
		configureService := factory.CreateConfigureService(appContext)

		request := public.WorkspaceSetupRequest{
			Mode: public.New,
			Path: t.TempDir(),
		}

		// STEP: Act
		actual, err := configureService.InitializeWorkspaceWithSetup(request)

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

		request := public.WorkspaceSetupRequest{
			Mode: public.New,
			Path: t.TempDir(),
		}

		// STEP: Act
		actual, err := configureService.InitializeWorkspaceWithSetup(request)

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
		if err := os.WriteFile(filepath.Join(workspacePath, "ariadne.yaml"), []byte(ariadneYAML), 0600); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		request := public.WorkspaceSetupRequest{
			Mode: public.Existing,
			Path: workspacePath,
		}

		// STEP: Act
		actual, err := configureService.InitializeWorkspaceWithSetup(request)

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

	// TEST: Error (Invalid Setup Mode)
	t.Run("Error_InvalidSetupMode", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		request := public.WorkspaceSetupRequest{
			Mode: public.WorkspaceSetupMode("Invalid"),
			Path: t.TempDir(),
		}

		// STEP: Act
		actual, err := configureService.InitializeWorkspaceWithSetup(request)

		// STEP: Assert
		// NOTE: Error
		if err == nil {
			t.Fatal("Error must not be nil")
		}
		if !errors.Is(err, appbase.ErrUnexpectedError) {
			t.Errorf("Error: got %v, want %v", err, appbase.ErrUnexpectedError)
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
		// NOTE: Create a directory named configure.yaml to force a configuration save failure.
		if err := os.Mkdir(filepath.Join(userAreaPath, "configure.yaml"), 0700); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		request := public.WorkspaceSetupRequest{
			Mode: public.New,
			Path: t.TempDir(),
		}

		// STEP: Act
		actual, err := configureService.InitializeWorkspaceWithSetup(request)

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

	// TEST: InvalidConfiguration (Ariadne Create Failure)
	t.Run("InvalidConfiguration_AriadneCreateFailure", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		workspacePath := t.TempDir()
		// NOTE: Create a directory named ariadne.yaml to force a file creation failure.
		if err := os.Mkdir(filepath.Join(workspacePath, "ariadne.yaml"), 0700); err != nil {
			t.Fatal(err)
		}
		configureService := factory.CreateConfigureService(appContext)

		request := public.WorkspaceSetupRequest{
			Mode: public.New,
			Path: workspacePath,
		}

		// STEP: Act
		actual, err := configureService.InitializeWorkspaceWithSetup(request)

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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlを作成できません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
		}
	})

	// TEST: InvalidConfiguration (Ariadne Not Found)
	t.Run("InvalidConfiguration_AriadneNotFound", func(t *testing.T) {
		// STEP: Arrange
		appContext := helper.NewTestAppContextWithUserArea(t, t.TempDir())
		configureService := factory.CreateConfigureService(appContext)

		request := public.WorkspaceSetupRequest{
			Mode: public.Existing,
			Path: t.TempDir(),
		}

		// STEP: Act
		actual, err := configureService.InitializeWorkspaceWithSetup(request)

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
		if actual.Status != public.InvalidConfiguration {
			t.Errorf("Status: got %q, want %q", actual.Status, public.InvalidConfiguration)
		}

		// NOTE: Message
		expectedMessage := "ariadne.yamlが存在しません。"
		if actual.Message != expectedMessage {
			t.Errorf("Message: got %q, want %q", actual.Message, expectedMessage)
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
