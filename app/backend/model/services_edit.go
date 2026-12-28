package model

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
func (e *ServicesEdit) Build() (*Services, error) {
	services := NewServices()

	for _, entry := range e.entries {
		switch entry.status {
		case serviceUnchanged:
			if err := services.AddService(entry.original); err != nil {
				return nil, err
			}
			// TODO: Handle added, edited, and deleted entries.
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
}
