package public

// SECTION: Backend Error

// TYPE:
type BackendError struct {
	ErrorType string
	Message   string
}

// FUNCTION: Public Method
func (e *BackendError) Error() string {
	return e.Message
}
