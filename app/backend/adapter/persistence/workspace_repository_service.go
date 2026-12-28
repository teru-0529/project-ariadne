package persistence

import (
	"fmt"
	"path/filepath"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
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

// FUNCTION: Public Method
func (r *WorkspaceRepository) SaveServices(services *model.Services) error {
	source, hash, err := r.readAriadne()
	if err != nil {
		return err
	}

	if err := r.checkAriadneHash(hash); err != nil {
		return err
	}

	rebuiltServices := rebuildServices(services, source.Services)
	rebuilt := rebuildAriadneWithServices(source, rebuiltServices)

	// TODO: Remove the temporary logging of rebuilt Ariadne.
	data, err := encodeAriadne(rebuilt)
	if err != nil {
		return err
	}
	appbase.Info(r.appContext, fmt.Sprintf("Rebuilt Ariadne:\n%s", string(data)))

	path := filepath.Join(r.appContext.GetWorkspacePath(), "ariadne.yaml")

	return r.writeAriadne(path, rebuilt)
}
