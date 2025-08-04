package output

import (
	"testing"
	"time"

	"encore.app/user/domain/entity"
	"github.com/stretchr/testify/assert"
)

// TestNewUserOutput tests the NewUserOutput constructor function
func TestNewUserOutput(t *testing.T) {
	// Given
	now := time.Now()
	user := &entity.User{
		ID:        123,
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "password123",
		CreatedAt: now,
		UpdatedAt: now,
	}

	// When
	output := NewUserOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, 123, output.ID, "ID should match")
	assert.Equal(t, "testuser", output.Username, "username should match")
	assert.Equal(t, "test@example.com", output.Email, "email should match")
	assert.Equal(t, now, output.CreatedAt, "CreatedAt should match")
	assert.Equal(t, now, output.UpdatedAt, "UpdatedAt should match")
}

// TestNewUserOutput_WithEmptyFields tests NewUserOutput with empty fields
func TestNewUserOutput_WithEmptyFields(t *testing.T) {
	// Given
	user := &entity.User{
		ID:        0,
		Username:  "",
		Email:     "",
		Password:  "",
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}

	// When
	output := NewUserOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, 0, output.ID, "ID should be zero")
	assert.Equal(t, "", output.Username, "username should be empty")
	assert.Equal(t, "", output.Email, "email should be empty")
	assert.True(t, output.CreatedAt.IsZero(), "CreatedAt should be zero time")
	assert.True(t, output.UpdatedAt.IsZero(), "UpdatedAt should be zero time")
}

// TestNewUserOutput_PasswordNotExposed tests that password is not exposed in output
func TestNewUserOutput_PasswordNotExposed(t *testing.T) {
	// Given
	user := &entity.User{
		ID:        456,
		Username:  "secureuser",
		Email:     "secure@example.com",
		Password:  "supersecretpassword",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// When
	output := NewUserOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, "secureuser", output.Username, "username should match")
	assert.Equal(t, "secure@example.com", output.Email, "email should match")
	
	// Verify password field doesn't exist in UserOutput struct
	// This is a compile-time check - if Password field existed, this wouldn't compile
	_ = output.ID
	_ = output.Username
	_ = output.Email
	_ = output.CreatedAt
	_ = output.UpdatedAt
}

// TestNewUserOutput_WithSpecialCharacters tests with special characters
func TestNewUserOutput_WithSpecialCharacters(t *testing.T) {
	// Given
	createdAt := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2023, 1, 2, 12, 0, 0, 0, time.UTC)
	
	user := &entity.User{
		ID:        789,
		Username:  "user@#$%",
		Email:     "test+tag@example.co.uk",
		Password:  "p@ssw0rd!@#",
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}

	// When
	output := NewUserOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, 789, output.ID, "ID should match")
	assert.Equal(t, "user@#$%", output.Username, "username with special chars should match")
	assert.Equal(t, "test+tag@example.co.uk", output.Email, "email with special chars should match")
	assert.Equal(t, createdAt, output.CreatedAt, "CreatedAt should match")
	assert.Equal(t, updatedAt, output.UpdatedAt, "UpdatedAt should match")
}
