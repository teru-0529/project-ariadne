package model

import (
	"fmt"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
)

// SECTION: ServicesEdit

// TYPE:
type ServicesEdit struct {
	entries []*serviceEditEntry

	// TODO: Remove the temporary logging callback.
	log func(string)
}

// FUNCTION: Constructor
func newServicesEdit(services []*Service) *ServicesEdit {
	entries := make([]*serviceEditEntry, 0, len(services))

	for _, service := range services {
		entries = append(entries, &serviceEditEntry{
			status:   serviceUnchanged,
			original: service,
		})
	}

	return &ServicesEdit{
		entries: entries,
	}
}

// FUNCTION:
func (e *ServicesEdit) Apply(changes []ServicesChange) error {
	for _, change := range changes {
		if err := change.apply(e); err != nil {
			return err
		}
	}

	return nil
}

// FUNCTION: Public Method
func (e *ServicesEdit) Add(id string, name string) error {
	e.entries = append(e.entries, &serviceEditEntry{
		status: serviceAdded,
		edit: &ServiceEdit{
			id:   id,
			name: name,
		},
	})

	return nil
}

// FUNCTION: Public Method
func (e *ServicesEdit) Edit(id string) (*ServiceEdit, error) {
	for _, entry := range e.entries {
		if entry.original == nil || entry.original.ID() != id {
			continue
		}

		switch entry.status {
		case serviceUnchanged:
			entry.edit = &ServiceEdit{
				id:   entry.original.ID(),
				name: entry.original.Name(),
			}
			entry.status = serviceEdited
			return entry.edit, nil
		case serviceEdited:
			return entry.edit, nil
		default:
			return nil, fmt.Errorf(
				"%w: service cannot be edited: %s",
				appbase.ErrUnexpectedError,
				id,
			)
		}
	}

	return nil, fmt.Errorf(
		"%w: service not found: %s",
		appbase.ErrUnexpectedError,
		id,
	)
}

// FUNCTION: Public Method
func (e *ServicesEdit) Delete(id string) error {
	for _, entry := range e.entries {
		if entry.original == nil || entry.original.ID() != id {
			continue
		}

		if entry.status != serviceUnchanged {
			return fmt.Errorf(
				"%w: service cannot be deleted: %s",
				appbase.ErrUnexpectedError,
				id,
			)
		}

		entry.status = serviceDeleted
		return nil
	}

	return fmt.Errorf(
		"%w: service not found: %s",
		appbase.ErrUnexpectedError,
		id,
	)
}

// FUNCTION: Public Method
func (e *ServicesEdit) Build() (*Services, error) {
	services := NewServices()

	for _, entry := range e.entries {
		switch entry.status {
		case serviceUnchanged:
			if err := services.AddService(entry.original); err != nil {
				return nil, err
			}
		case serviceAdded, serviceEdited:
			service, err := NewService(entry.edit.id, entry.edit.name)
			if err != nil {
				return nil, err
			}

			if err := services.AddService(service); err != nil {
				return nil, err
			}
		case serviceDeleted:
			continue
		}
	}

	return services, nil
}

// FUNCTION: Setter
// TODO: Remove the temporary logging callback setter.
func (e *ServicesEdit) SetLog(log func(string)) {
	e.log = log
}

// SECTION: ServiceEditEntry

// TYPE:
type serviceEditStatus int

// CONSTANT:
const (
	serviceUnchanged serviceEditStatus = iota
	serviceAdded
	serviceEdited
	serviceDeleted
)

// TYPE:
type serviceEditEntry struct {
	status   serviceEditStatus
	original *Service
	edit     *ServiceEdit
}

// SECTION: ServiceEdit

// TYPE:
type ServiceEdit struct {
	id   string
	name string
}

// FUNCTION: Setter
func (e *ServiceEdit) SetName(name string) {
	e.name = name
}
