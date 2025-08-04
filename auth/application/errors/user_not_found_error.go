package errors

type UserNotFoundError struct {
	Message string
}

func NewUserNotFoundError(message string) *UserNotFoundError {
	return &UserNotFoundError{Message: message}
}

func (e *UserNotFoundError) Error() string {
	return e.Message
}

func IsUserNotFoundError(err error) bool {
	_, ok := err.(*UserNotFoundError)
	return ok
}
