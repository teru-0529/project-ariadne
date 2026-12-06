package appbase

import (
	"errors"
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
func (c *AppContext) LoadConfiguration() error {
	data, err := os.ReadFile(filepath.Join(c.userAreaPath, "configure.yaml"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %w", ErrConfigurationNotFound, err)
		}
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	var config configuration
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	if err := validateWorkspacePath(config.WorkspacePath); err != nil {
		return err
	}

	c.workspacePath = config.WorkspacePath
	return nil
}

// FUNCTION: Public Method
func (c *AppContext) CreateConfiguration(workspacePath string) error {
	if err := validateWorkspacePath(workspacePath); err != nil {
		return err
	}

	config := configuration{
		WorkspacePath: workspacePath,
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	if err := os.MkdirAll(c.userAreaPath, 0700); err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	if err := os.WriteFile(filepath.Join(c.userAreaPath, "configure.yaml"), data, 0600); err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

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
func validateWorkspacePath(path string) error {
	if path == "" || !filepath.IsAbs(path) {
		return fmt.Errorf("%w: invalid workspace path", ErrUnexpectedError)
	}

	return nil
}
