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
	environment    string
	userAreaPath   string
	workspacePath  string
	ariadneHash    string
	ariadneStatus  AriadneStatus
	repositoryInfo *RepositoryInfo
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

// FUNCTION: Getter
func (c *AppContext) GetAriadneStatus() (AriadneStatus, *RepositoryInfo) {
	return c.ariadneStatus, c.repositoryInfo
}

// FUNCTION: Public Method
func (c *AppContext) RefreshAriadneStatus() {
	c.ariadneStatus, c.repositoryInfo =
		inspectAriadneStatus(filepath.Join(c.workspacePath, "ariadne.yaml"))

	// TODO: Remove temporary verification log.
	Info(c, fmt.Sprintf(
		"Ariadne status refreshed: %s, RepositoryPath: %s, Reference: %s %v, ChangeStatus: %s",
		c.ariadneStatus,
		c.repositoryInfo.RepositoryPath,
		c.repositoryInfo.Reference.Type,
		c.repositoryInfo.Reference.Names,
		c.repositoryInfo.ChangeStatus,
	))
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

	return c.SetWorkspacePath(config.WorkspacePath)
}

// FUNCTION: Public Method
func (c *AppContext) SaveConfiguration() error {
	config := configuration{
		WorkspacePath: c.workspacePath,
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	if err := os.MkdirAll(c.userAreaPath, 0700); err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	if err := SafeWrite(filepath.Join(c.userAreaPath, "configure.yaml"), data); err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	return nil
}

// FUNCTION: Public Method
func (c *AppContext) DeleteConfiguration() error {
	path := filepath.Join(c.userAreaPath, "configure.yaml")

	if err := os.Remove(path); err != nil {
		return fmt.Errorf("%w: %w", ErrUnexpectedError, err)
	}

	return nil
}

// FUNCTION: Public Method
func (c *AppContext) GetWorkspacePath() string {
	return c.workspacePath
}

// FUNCTION: Setter
func (c *AppContext) SetWorkspacePath(path string) error {
	if err := validateWorkspacePath(path); err != nil {
		return err
	}

	c.workspacePath = path
	return nil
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
