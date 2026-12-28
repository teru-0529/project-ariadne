package public

// SECTION: Request Models

// TYPE:
type CreateServiceRequest struct {
	ID   string
	Name string
}

// TYPE:
type EditServiceRequest struct {
	ID      string
	Changes []ServiceChange
}

// TYPE:
type DeleteServiceRequest struct {
	ID string
}

// SECTION: Change Model

// TYPE:
type ServiceChange struct {
	Type  ServiceChangeType
	Value any
}

// TYPE:
type ServiceChangeType string

// CONSTANT:
const (
	ServiceChangeName ServiceChangeType = "name"
)
