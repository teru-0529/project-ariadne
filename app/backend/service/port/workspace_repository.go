package port

import "github.com/teru-0529/project-ariadne/app/backend/model"

// SECTION: Repository Interface

// TYPE:
type WorkspaceRepository interface {
	GetSchemaVersion() int
	CreateAriadne() error
	LoadAriadne() error
	ResetAriadne() error

	GetServices() (*model.Services, error)
}
