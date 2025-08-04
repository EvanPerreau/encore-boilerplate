package input

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUpdateUserInput_Fields tests the struct fields and JSON tags
func TestUpdateUserInput_Fields(t *testing.T) {
	// Given
	username := "newusername"
	email := "newemail@example.com"
	password := "newpassword"

	input := &UpdateUserInput{
		ID:       123,
		Username: &username,
		Email:    &email,
		Password: &password,
	}

	// Then
	assert.Equal(t, 123, input.ID, "ID should match")
	assert.NotNil(t, input.Username, "Username pointer should not be nil")
	assert.Equal(t, "newusername", *input.Username, "Username value should match")
	assert.NotNil(t, input.Email, "Email pointer should not be nil")
	assert.Equal(t, "newemail@example.com", *input.Email, "Email value should match")
	assert.NotNil(t, input.Password, "Password pointer should not be nil")
	assert.Equal(t, "newpassword", *input.Password, "Password value should match")
}

// TestUpdateUserInput_WithNilPointers tests the struct with nil pointers
func TestUpdateUserInput_WithNilPointers(t *testing.T) {
	// Given
	input := &UpdateUserInput{
		ID:       456,
		Username: nil,
		Email:    nil,
		Password: nil,
	}

	// Then
	assert.Equal(t, 456, input.ID, "ID should match")
	assert.Nil(t, input.Username, "Username should be nil")
	assert.Nil(t, input.Email, "Email should be nil")
	assert.Nil(t, input.Password, "Password should be nil")
}

// TestUpdateUserInput_PartialUpdate tests partial updates
func TestUpdateUserInput_PartialUpdate(t *testing.T) {
	// Given
	username := "onlyusername"

	input := &UpdateUserInput{
		ID:       789,
		Username: &username,
		Email:    nil,
		Password: nil,
	}

	// Then
	assert.Equal(t, 789, input.ID, "ID should match")
	assert.NotNil(t, input.Username, "Username should not be nil")
	assert.Equal(t, "onlyusername", *input.Username, "Username should match")
	assert.Nil(t, input.Email, "Email should be nil for partial update")
	assert.Nil(t, input.Password, "Password should be nil for partial update")
}

// TestUpdateUserInput_WithEmptyStrings tests with empty string values
func TestUpdateUserInput_WithEmptyStrings(t *testing.T) {
	// Given
	emptyUsername := ""
	emptyEmail := ""
	emptyPassword := ""

	input := &UpdateUserInput{
		ID:       100,
		Username: &emptyUsername,
		Email:    &emptyEmail,
		Password: &emptyPassword,
	}

	// Then
	assert.Equal(t, 100, input.ID, "ID should match")
	assert.NotNil(t, input.Username, "Username pointer should not be nil")
	assert.Equal(t, "", *input.Username, "Username should be empty string")
	assert.NotNil(t, input.Email, "Email pointer should not be nil")
	assert.Equal(t, "", *input.Email, "Email should be empty string")
	assert.NotNil(t, input.Password, "Password pointer should not be nil")
	assert.Equal(t, "", *input.Password, "Password should be empty string")
}
