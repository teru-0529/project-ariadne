package persistence

import "github.com/teru-0529/project-ariadne/app/backend/model"

// SECTION: Repository

// FUNCTION: Public Method
func (r *WorkspaceRepository) GetServices() (*model.Services, error) {
	source, _, err := r.readAriadne()
	if err != nil {
		return nil, err
	}

	return toServices(source.Services)
}
