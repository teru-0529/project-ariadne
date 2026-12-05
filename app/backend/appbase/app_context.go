package appbase

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// SECTION: AppContext

// TYPE:
type AppContext struct {
	environment   string
	userAreaPath  string
	workspacePath string
	ariadneHash   string
}

// FUNCTION: Constructor
func NewAppContext() (*AppContext, error) {
	userAreaPath, err := resolveUserAreaPath()
	if err != nil {
		return nil, err
	}

	return &AppContext{
		environment:  environment,
		userAreaPath: userAreaPath,
	}, nil
}

// FUNCTION: Getter
func (c *AppContext) GetEnvironment() string {
	return c.environment
}

// FUNCTION: Getter
func (c *AppContext) GetAriadneHash() string {
	return c.ariadneHash
}

// FUNCTION: Setter
func (c *AppContext) SetAriadneHash(hash string) {
	c.ariadneHash = hash
}

// FUNCTION: Public Method
func (c *AppContext) HasConfiguration() bool {
	info, err := os.Stat(filepath.Join(c.userAreaPath, "configure.yaml"))
	if err != nil {
		return false
	}

	return !info.IsDir()
}

// FUNCTION: Public Method
func (c *AppContext) LoadConfiguration() *string {
	data, err := os.ReadFile(filepath.Join(c.userAreaPath, "configure.yaml"))
	if err != nil {
		message := "configure.yamlが読み込めません。"
		return &message
	}

	var config configuration
	if err := yaml.Unmarshal(data, &config); err != nil {
		message := "configure.yamlが読み込めません。"
		return &message
	}

	if !isValidWorkspacePath(config.WorkspacePath) {
		message := "WorkspacePathが不正です。"
		return &message
	}

	c.workspacePath = config.WorkspacePath
	return nil
}

// FUNCTION: Public Method
func (c *AppContext) CreateConfiguration(workspacePath string) error {
	if !isValidWorkspacePath(workspacePath) {
		return fmt.Errorf("%w: invalid workspace path", ErrUnexpectedError)
	}

	config := configuration{
		WorkspacePath: workspacePath,
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	if err := os.MkdirAll(c.userAreaPath, 0700); err != nil {
		return fmt.Errorf("%w: %w", ErrWriteFailure, err)
	}

	if err := os.WriteFile(filepath.Join(c.userAreaPath, "configure.yaml"), data, 0600); err != nil {
		return fmt.Errorf("%w: %w", ErrWriteFailure, err)
	}

	c.workspacePath = workspacePath
	return nil
}

// FUNCTION: Public Method
func (c *AppContext) GetWorkspacePath() string {
	return c.workspacePath
}

// SECTION: Configuration

// TYPE:
type configuration struct {
	WorkspacePath string `yaml:"workspacePath"`
}

// SECTION: Package Functions

// FUNCTION: private Function
func isValidWorkspacePath(path string) bool {
	return path != "" && filepath.IsAbs(path)
}
