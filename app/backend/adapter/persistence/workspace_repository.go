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
	path := filepath.Join(r.appContext.GetWorkspacePath(), "ariadne.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %w", appbase.ErrFileNotFound, err)
		}
		return fmt.Errorf("%w: %w", appbase.ErrReadFailure, err)
	}

	source, err := decodeAriadne(data)
	if err != nil {
		return err
	}

	if err := validateHeader(source); err != nil {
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
	r.appContext.SetAriadneHash(calculateHash(data))

	return nil
}

// FUNCTION: Public Method
func (r *WorkspaceRepository) CreateAriadne() error {
	source := newAriadne()
	data, err := encodeAriadne(source)
	if err != nil {
		return err
	}

	path := filepath.Join(r.appContext.GetWorkspacePath(), "ariadne.yaml")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %w", appbase.ErrFileAlreadyExists, err)
		}
		return fmt.Errorf("%w: %w", appbase.ErrWriteFailure, err)
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()

	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("%w: %w", appbase.ErrWriteFailure, err)
	}

	return nil
}

// FUNCTION: Private Function
func calculateHash(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}
