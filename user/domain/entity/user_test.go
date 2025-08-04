package entity

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewUser(t *testing.T) {
	user := NewUser("username", "email", "password")

	assert.NotNil(t, user, "user should not be nil")
	assert.Equal(t, "username", user.Username)
	assert.Equal(t, "email", user.Email)
	assert.Equal(t, "password", user.Password)
	assert.False(t, user.CreatedAt.IsZero(), "CreatedAt should be set")
	assert.False(t, user.UpdatedAt.IsZero(), "UpdatedAt should be set")
}

func TestUpdateUser(t *testing.T) {
	user := NewUser("username", "email", "password")
	oldUpdatedAt := user.UpdatedAt

	time.Sleep(10 * time.Millisecond)

	// Create string variables to take their addresses
	newUsername := "new_username"
	newEmail := "new_email"
	newPassword := "new_password"

	user.Update(
		&newUsername,
		&newEmail,
		&newPassword,
	)

	assert.Equal(t, "new_username", user.Username)
	assert.Equal(t, "new_email", user.Email)
	assert.Equal(t, "new_password", user.Password)
	assert.False(t, user.UpdatedAt.IsZero(), "UpdatedAt should be set")
	assert.True(t, user.UpdatedAt.After(oldUpdatedAt), "UpdatedAt should be updated")
}
