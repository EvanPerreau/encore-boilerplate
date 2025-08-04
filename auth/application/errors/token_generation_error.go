package errors

type TokenGenerationError struct {
	Message string
}

func NewTokenGenerationError(message string) *TokenGenerationError {
	return &TokenGenerationError{Message: message}
}

func (e *TokenGenerationError) Error() string {
	return e.Message
}

func IsTokenGenerationError(err error) bool {
	_, ok := err.(*TokenGenerationError)
	return ok
}
