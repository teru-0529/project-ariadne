package model

// SECTION: DB

// TYPE:
type DB struct{}

// FUNCTION: Constructor
func NewDB() (*DB, error) {
	return &DB{}, nil
}
