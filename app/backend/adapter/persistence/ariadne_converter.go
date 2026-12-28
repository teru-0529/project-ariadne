package persistence

import (
	"fmt"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"github.com/teru-0529/project-ariadne/app/backend/model"
)

// SECTION: Elements Conversion

// FUNCTION: Private Function
func toElements(source *elements) (*model.Elements, error) {
	if source == nil {
		return nil, fmt.Errorf("%w: elements: required field is missing", appbase.ErrInvalidData)
	}

	return model.NewElements(), nil
}

// SECTION: Services Conversion

// FUNCTION: Private Function
func toServices(source *[]service) (*model.Services, error) {
	if source == nil {
		return nil, fmt.Errorf("%w: services: required field is missing", appbase.ErrInvalidData)
	}

	result := model.NewServices()

	for i, item := range *source {
		if item.ID == nil {
			return nil, fmt.Errorf("%w: services[%d].id: required field is missing", appbase.ErrInvalidData, i)
		}

		if item.Name == nil {
			return nil, fmt.Errorf("%w: services[%d].name: required field is missing", appbase.ErrInvalidData, i)
		}

		// NOTE: Validate the ID and name of each service.
		service, err := model.NewService(*item.ID, *item.Name)
		if err != nil {
			return nil, fmt.Errorf("%w: services[%d]: %w", appbase.ErrInvalidData, i, err)
		}

		// NOTE: Adding a service may fail if its ID is already in use.
		if err := result.AddService(service); err != nil {
			return nil, fmt.Errorf("%w: services[%d]: %w", appbase.ErrInvalidData, i, err)
		}
	}

	return result, nil
}

// FUNCTION: Private Function
func rebuildServices(services *model.Services, source *[]service) *[]service {
	existing := make(map[string]service, len(*source))

	for _, item := range *source {
		existing[*item.ID] = item
	}

	items := services.List()
	result := make([]service, 0, len(items))

	for _, item := range items {
		id := item.ID()
		name := item.Name()

		rebuilt := service{
			ID:   &id,
			Name: &name,
		}

		if original, ok := existing[id]; ok {
			rebuilt.DB = original.DB
			rebuilt.API = original.API
		} else {
			rebuilt.DB = &db{}
			rebuilt.API = &api{}
		}

		result = append(result, rebuilt)
	}

	return &result
}

// SECTION: DB Conversion

// FUNCTION: Private Function
func toDB(source *db) (*model.DB, error) {
	if source == nil {
		return nil, fmt.Errorf("%w: db: required field is missing", appbase.ErrInvalidData)
	}

	return model.NewDB(), nil
}

// SECTION: API Conversion

// FUNCTION: Private Function
func toAPI(source *api) (*model.API, error) {
	if source == nil {
		return nil, fmt.Errorf("%w: api: required field is missing", appbase.ErrInvalidData)
	}

	return model.NewAPI(), nil
}

// SECTION: Ariadne Reconstruction

// FUNCTION: Private Function
func rebuildAriadneWithServices(source *ariadne, services *[]service) *ariadne {
	version := schemaVersion

	return &ariadne{
		Title:         source.Title,
		SchemaVersion: &version,
		Elements:      source.Elements,
		Services:      services,
	}
}
