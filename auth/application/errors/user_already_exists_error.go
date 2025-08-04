package errors

type UserAlreadyExistsError struct {
	Message string
}

func NewUserAlreadyExistsError(message string) *UserAlreadyExistsError {
	return &UserAlreadyExistsError{Message: message}
}

func (e *UserAlreadyExistsError) Error() string {
	return e.Message
}

func IsUserAlreadyExistsError(err error) bool {
	_, ok := err.(*UserAlreadyExistsError)
	return ok
}
