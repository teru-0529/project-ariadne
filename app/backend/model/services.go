package model

import "github.com/teru-0529/project-ariadne/app/backend/appbase"

// SECTION: Service

// TYPE:
type Service struct {
	id   string
	name string
}

// FUNCTION: Constructor
func NewService(id string, name string) (*Service, error) {
	if err := validateServiceID(id); err != nil {
		return nil, err
	}

	if err := validateServiceName(name); err != nil {
		return nil, err
	}

	return &Service{
		id:   id,
		name: name,
	}, nil
}

// FUNCTION: Getter
func (s *Service) ID() string {
	return s.id
}

// FUNCTION: Getter
func (s *Service) Name() string {
	return s.name
}

// SECTION: Services

// TYPE:
type Services struct {
	services []*Service
}

// FUNCTION: Constructor
func NewServices() *Services {
	return &Services{
		services: []*Service{},
	}
}

// FUNCTION: Getter
func (s *Services) List() []*Service {
	return s.services
}

// FUNCTION: Public Method
func (s *Services) AddService(service *Service) error {
	if service == nil {
		return &appbase.ModelValidationError{
			Model:  "Services",
			Field:  "Service",
			Detail: "must not be nil",
		}
	}

	for _, existing := range s.services {
		if existing.ID() == service.ID() {
			return &appbase.ModelValidationError{
				Model:  "Services",
				Field:  "ID",
				Detail: "duplicate key: " + service.ID(),
			}
		}
	}

	s.services = append(s.services, service)
	return nil
}

// FUNCTION: Public Method
func (s *Services) Edit() *ServicesEdit {
	return newServicesEdit(s.services)
}
