package persistence

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
)

// SECTION: Repository

// TYPE:
type WorkspaceRepository struct {
	appContext *appbase.AppContext
}

// FUNCTION: Constructor
func NewWorkspaceRepository(appContext *appbase.AppContext) *WorkspaceRepository {
	return &WorkspaceRepository{
		appContext: appContext,
	}
}

// FUNCTION: Public Method
func (r *WorkspaceRepository) GetSchemaVersion() int {
	return schemaVersion
}

// FUNCTION: Public Method
func (r *WorkspaceRepository) LoadAriadne() error {
	source, hash, err := r.readAriadne()
	if err != nil {
		return err
	}

	if _, err := toElements(source.Elements); err != nil {
		return err
	}
	if _, err := toServices(source.Services); err != nil {
		return err
	}
	for i, item := range *source.Services {
		if _, err := toDB(item.DB); err != nil {
			return fmt.Errorf("services[%d]: %w", i, err)
		}
		if _, err := toAPI(item.API); err != nil {
			return fmt.Errorf("services[%d]: %w", i, err)
		}
	}

	// NOTE: Update the hash only after successful validation.
	r.appContext.SetAriadneHash(hash)

	return nil
}

// FUNCTION: Public Method
func (r *WorkspaceRepository) CreateAriadne() error {
	path := filepath.Join(r.appContext.GetWorkspacePath(), "ariadne.yaml")

	if _, err := os.Stat(path); err == nil {
		return appbase.ErrFileAlreadyExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %w", appbase.ErrReadFailure, err)
	}

	return r.writeAriadne(path, newAriadne())
}

// FUNCTION: Public Method
func (r *WorkspaceRepository) ResetAriadne() error {
	path := filepath.Join(r.appContext.GetWorkspacePath(), "ariadne.yaml")

	return r.writeAriadne(path, newAriadne())
}

// FUNCTION: Private Method
func (r *WorkspaceRepository) readAriadne() (*ariadne, string, error) {
	path := filepath.Join(r.appContext.GetWorkspacePath(), "ariadne.yaml")

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", fmt.Errorf("%w: %w", appbase.ErrFileNotFound, err)
		}
		return nil, "", fmt.Errorf("%w: %w", appbase.ErrReadFailure, err)
	}

	source, err := decodeAriadne(data)
	if err != nil {
		return nil, "", err
	}

	if err := validateHeader(source); err != nil {
		return nil, "", err
	}

	return source, calculateHash(data), nil
}

// FUNCTION: Private Method
func (r *WorkspaceRepository) checkAriadneHash(hash string) error {
	if hash != r.appContext.GetAriadneHash() {
		return appbase.ErrAriadneModified
	}

	return nil
}

// FUNCTION: Private Method
func (r *WorkspaceRepository) writeAriadne(path string, source *ariadne) error {
	data, err := encodeAriadne(source)
	if err != nil {
		return err
	}

	if err := appbase.SafeWrite(path, data); err != nil {
		return err
	}

	r.appContext.SetAriadneHash(calculateHash(data))

	return nil
}

// FUNCTION: Private Function
func calculateHash(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}
