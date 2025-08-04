package entity

import "time"

type User struct {
	ID        int
	Username  string
	Email     string
	Password  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewUser(username, email, password string) *User {
	return &User{
		Username:  username,
		Email:     email,
		Password:  password,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (u *User) Update(username, email, password *string) {
	if username != nil {
		u.Username = *username
	}
	if email != nil {
		u.Email = *email
	}
	if password != nil {
		u.Password = *password
	}
	u.UpdatedAt = time.Now()
}
