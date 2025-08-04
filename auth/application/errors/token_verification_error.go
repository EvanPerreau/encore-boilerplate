package errors

type TokenVerificationError struct {
	Message string
}

func NewTokenVerificationError(message string) *TokenVerificationError {
	return &TokenVerificationError{Message: message}
}

func (e *TokenVerificationError) Error() string {
	return e.Message
}

func IsTokenVerificationError(err error) bool {
	_, ok := err.(*TokenVerificationError)
	return ok
}
