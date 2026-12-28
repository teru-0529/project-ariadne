package persistence

import (
	"github.com/teru-0529/project-ariadne/app/backend/model"
	"github.com/teru-0529/project-ariadne/app/backend/service/port"
)

// SECTION: Repository

// FUNCTION: Public Method
func (r *WorkspaceRepository) GetServices(hashCheck port.HashCheck) (*model.Services, error) {
	source, hash, err := r.readAriadne()
	if err != nil {
		return nil, err
	}

	if hashCheck == port.WithHashCheck {
		if err := r.checkAriadneHash(hash); err != nil {
			return nil, err
		}
	}

	return toServices(source.Services)
}
