package persistence

import (
	"fmt"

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
	_, hash, err := r.readAriadne()
	if err != nil {
		return err
	}

	if err := r.checkAriadneHash(hash); err != nil {
		return err
	}

	// TODO: Save the updated services.
	items := services.List()
	appbase.Info(r.appContext, fmt.Sprintf("Updated Services: %d items(From Adapter)", len(items)))

	for _, item := range items {
		appbase.Info(r.appContext, fmt.Sprintf("ID=%s, Name=%s", item.ID(), item.Name()))
	}

	return nil
}
