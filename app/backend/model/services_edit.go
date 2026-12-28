package model

// SECTION: ServicesEdit

// TYPE:
type ServicesEdit struct {
	// TODO: Remove the temporary logging callback.
	log func(string)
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
	// TODO: Build services from the edit entries.
	return NewServices(), nil
}

// FUNCTION: Setter
// TODO: Remove the temporary logging callback setter.
func (e *ServicesEdit) SetLog(log func(string)) {
	e.log = log
}
