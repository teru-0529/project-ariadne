package model

import (
	"fmt"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
)

// SECTION: ServicesChange

// TYPE:
type ServicesChange interface {
	apply(edit *ServicesEdit) error
}

// SECTION: AddServiceChange

// TYPE:
type AddServiceChange struct {
	id   string
	name string
}

// FUNCTION: Constructor
func NewAddServiceChange(id string, name string) ServicesChange {
	return &AddServiceChange{
		id:   id,
		name: name,
	}
}

// FUNCTION:
func (c *AddServiceChange) apply(edit *ServicesEdit) error {
	return edit.Add(c.id, c.name)
}

// SECTION: ServiceNameChange

// TYPE:
type ServiceNameChange struct {
	id   string
	name string
}

// FUNCTION: Constructor
func NewServiceNameChange(id string, value any) (ServicesChange, error) {
	name, ok := value.(string)
	if !ok {
		return nil, fmt.Errorf(
			"%w: invalid service name change value type: %T",
			appbase.ErrUnexpectedError,
			value,
		)
	}

	return &ServiceNameChange{
		id:   id,
		name: name,
	}, nil
}

// FUNCTION:
func (c *ServiceNameChange) apply(edit *ServicesEdit) error {
	serviceEdit, err := edit.Edit(c.id)
	if err != nil {
		return err
	}

	serviceEdit.SetName(c.name)
	return nil
}

// SECTION: DeleteServiceChange

// TYPE:
type DeleteServiceChange struct {
	id string
}

// FUNCTION: Constructor
func NewDeleteServiceChange(id string) ServicesChange {
	return &DeleteServiceChange{
		id: id,
	}
}

// FUNCTION:
func (c *DeleteServiceChange) apply(edit *ServicesEdit) error {
	return edit.Delete(c.id)
}
