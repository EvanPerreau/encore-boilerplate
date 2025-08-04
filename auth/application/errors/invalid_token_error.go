package errors

type InvalidTokenError struct {
	Message string
}

func NewInvalidTokenError(message string) *InvalidTokenError {
	return &InvalidTokenError{Message: message}
}

func (e *InvalidTokenError) Error() string {
	return e.Message
}

func IsInvalidTokenError(err error) bool {
	_, ok := err.(*InvalidTokenError)
	return ok
}
