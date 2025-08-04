package input

import "encore.app/user/domain/entity"

type CreateUserInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (u *CreateUserInput) ToUser() *entity.User {
	return &entity.User{
		Username: u.Username,
		Email:    u.Email,
		Password: u.Password,
	}
}
