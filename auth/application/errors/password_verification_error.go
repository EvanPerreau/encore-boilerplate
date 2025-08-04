package errors

type PasswordVerificationError struct {
	Message string
}

func NewPasswordVerificationError(message string) *PasswordVerificationError {
	return &PasswordVerificationError{Message: message}
}

func (e *PasswordVerificationError) Error() string {
	return e.Message
}

func IsPasswordVerificationError(err error) bool {
	_, ok := err.(*PasswordVerificationError)
	return ok
}
