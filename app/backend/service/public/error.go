package public

// SECTION: Public Error

// TYPE:
type PublicError struct {
	Processed bool
	Message   string
}

// FUNCTION: Public Method
func (e *PublicError) Error() string {
	return e.Message
}
