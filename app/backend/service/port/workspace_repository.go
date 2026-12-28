package port

import "github.com/teru-0529/project-ariadne/app/backend/model"

// SECTION: Hash Check

// TYPE:
type HashCheck bool

// CONSTANT:
const (
	WithHashCheck    HashCheck = true
	WithoutHashCheck HashCheck = false
)

// SECTION: Repository Interface

// TYPE:
type WorkspaceRepository interface {
	GetSchemaVersion() int
	CreateAriadne() error
	LoadAriadne() error
	ResetAriadne() error

	GetServices(hashCheck HashCheck) (*model.Services, error)
	SaveServices(services *model.Services) error
}
