package model

// SECTION: API

// TYPE:
type API struct{}

// FUNCTION: Constructor
func NewAPI() (*API, error) {
	return &API{}, nil
}
