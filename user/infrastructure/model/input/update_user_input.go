package input

type UpdateUserInput struct {
	ID       int     `json:"id"`
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Password *string `json:"password"`
}
