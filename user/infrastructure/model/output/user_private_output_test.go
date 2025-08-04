package output

import (
	"testing"
	"time"

	"encore.app/user/domain/entity"
	"github.com/stretchr/testify/assert"
)

// TestNewUserPrivateOutput tests the NewUserPrivateOutput constructor function
func TestNewUserPrivateOutput(t *testing.T) {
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
	output := NewUserPrivateOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, 123, output.ID, "ID should match")
	assert.Equal(t, "testuser", output.Username, "username should match")
	assert.Equal(t, "test@example.com", output.Email, "email should match")
	assert.Equal(t, "password123", output.Password, "password should match")
	assert.Equal(t, now, output.CreatedAt, "CreatedAt should match")
	assert.Equal(t, now, output.UpdatedAt, "UpdatedAt should match")
}

// TestNewUserPrivateOutput_WithEmptyFields tests NewUserPrivateOutput with empty fields
func TestNewUserPrivateOutput_WithEmptyFields(t *testing.T) {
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
	output := NewUserPrivateOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, 0, output.ID, "ID should be zero")
	assert.Equal(t, "", output.Username, "username should be empty")
	assert.Equal(t, "", output.Email, "email should be empty")
	assert.Equal(t, "", output.Password, "password should be empty")
	assert.True(t, output.CreatedAt.IsZero(), "CreatedAt should be zero time")
	assert.True(t, output.UpdatedAt.IsZero(), "UpdatedAt should be zero time")
}

// TestNewUserPrivateOutput_PasswordIncluded tests that password is included in private output
func TestNewUserPrivateOutput_PasswordIncluded(t *testing.T) {
	// Given
	user := &entity.User{
		ID:        456,
		Username:  "adminuser",
		Email:     "admin@example.com",
		Password:  "supersecretpassword",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// When
	output := NewUserPrivateOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, "adminuser", output.Username, "username should match")
	assert.Equal(t, "admin@example.com", output.Email, "email should match")
	assert.Equal(t, "supersecretpassword", output.Password, "password should be included in private output")
}

// TestNewUserPrivateOutput_WithSpecialCharacters tests with special characters
func TestNewUserPrivateOutput_WithSpecialCharacters(t *testing.T) {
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
	output := NewUserPrivateOutput(user)

	// Then
	assert.NotNil(t, output, "output should not be nil")
	assert.Equal(t, 789, output.ID, "ID should match")
	assert.Equal(t, "user@#$%", output.Username, "username with special chars should match")
	assert.Equal(t, "test+tag@example.co.uk", output.Email, "email with special chars should match")
	assert.Equal(t, "p@ssw0rd!@#", output.Password, "password with special chars should match")
	assert.Equal(t, createdAt, output.CreatedAt, "CreatedAt should match")
	assert.Equal(t, updatedAt, output.UpdatedAt, "UpdatedAt should match")
}

// TestUserPrivateOutput_vs_UserOutput_PasswordDifference tests the difference between private and public output
func TestUserPrivateOutput_vs_UserOutput_PasswordDifference(t *testing.T) {
	// Given
	user := &entity.User{
		ID:        999,
		Username:  "compareuser",
		Email:     "compare@example.com",
		Password:  "secretpassword",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// When
	privateOutput := NewUserPrivateOutput(user)
	publicOutput := NewUserOutput(user)

	// Then
	// Both should have same basic fields
	assert.Equal(t, publicOutput.ID, privateOutput.ID, "IDs should match")
	assert.Equal(t, publicOutput.Username, privateOutput.Username, "usernames should match")
	assert.Equal(t, publicOutput.Email, privateOutput.Email, "emails should match")
	assert.Equal(t, publicOutput.CreatedAt, privateOutput.CreatedAt, "CreatedAt should match")
	assert.Equal(t, publicOutput.UpdatedAt, privateOutput.UpdatedAt, "UpdatedAt should match")
	
	// Private output should have password
	assert.Equal(t, "secretpassword", privateOutput.Password, "private output should include password")
}
