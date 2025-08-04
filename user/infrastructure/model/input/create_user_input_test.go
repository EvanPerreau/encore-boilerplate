package input

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCreateUserInput_ToUser tests the ToUser method of CreateUserInput
func TestCreateUserInput_ToUser(t *testing.T) {
	// Given
	input := &CreateUserInput{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	// When
	user := input.ToUser()

	// Then
	assert.NotNil(t, user, "user should not be nil")
	assert.Equal(t, "testuser", user.Username, "username should match")
	assert.Equal(t, "test@example.com", user.Email, "email should match")
	assert.Equal(t, "password123", user.Password, "password should match")
	assert.Equal(t, 0, user.ID, "ID should be zero value")
	assert.True(t, user.CreatedAt.IsZero(), "CreatedAt should be zero value")
	assert.True(t, user.UpdatedAt.IsZero(), "UpdatedAt should be zero value")
}

// TestCreateUserInput_ToUser_WithEmptyFields tests ToUser with empty fields
func TestCreateUserInput_ToUser_WithEmptyFields(t *testing.T) {
	// Given
	input := &CreateUserInput{
		Username: "",
		Email:    "",
		Password: "",
	}

	// When
	user := input.ToUser()

	// Then
	assert.NotNil(t, user, "user should not be nil")
	assert.Equal(t, "", user.Username, "username should be empty")
	assert.Equal(t, "", user.Email, "email should be empty")
	assert.Equal(t, "", user.Password, "password should be empty")
}

// TestCreateUserInput_ToUser_WithSpecialCharacters tests ToUser with special characters
func TestCreateUserInput_ToUser_WithSpecialCharacters(t *testing.T) {
	// Given
	input := &CreateUserInput{
		Username: "user@#$%",
		Email:    "test+tag@example.co.uk",
		Password: "p@ssw0rd!@#",
	}

	// When
	user := input.ToUser()

	// Then
	assert.NotNil(t, user, "user should not be nil")
	assert.Equal(t, "user@#$%", user.Username, "username with special chars should match")
	assert.Equal(t, "test+tag@example.co.uk", user.Email, "email with special chars should match")
	assert.Equal(t, "p@ssw0rd!@#", user.Password, "password with special chars should match")
}
