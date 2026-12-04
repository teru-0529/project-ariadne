package persistence

import (
	"fmt"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
)

// NOTE: Keep the schema version at 0.9 until the production release.
const (
	schemaVersionMajor = 0
	schemaVersionMinor = 9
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
func (r *WorkspaceRepository) GetSchemaVersion() string {
	return fmt.Sprintf("%d.%d", schemaVersionMajor, schemaVersionMinor)
}
