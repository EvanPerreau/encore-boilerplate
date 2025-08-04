package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHash(t *testing.T) {
	password := "my_secret_password"
	hash, err := Hash(password)

	require.NoError(t, err, "Hashing should not return an error")
	assert.NotEmpty(t, hash, "Hash should not be empty")
	assert.NotEqual(t, password, hash, "Hash should not be equal to the original password")

	// On vérifie aussi que le hash est valide avec VerifyHash
	err = VerifyHash(hash, password)
	assert.NoError(t, err, "VerifyHash should succeed for correct password")
}

func TestVerifyHash_CorrectPassword(t *testing.T) {
	password := "correct_password"
	hash, err := Hash(password)

	require.NoError(t, err)
	require.NotEmpty(t, hash)

	err = VerifyHash(hash, password)
	assert.NoError(t, err, "Password should match hash")
}

func TestVerifyHash_IncorrectPassword(t *testing.T) {
	password := "correct_password"
	hash, err := Hash(password)

	require.NoError(t, err)
	require.NotEmpty(t, hash)

	err = VerifyHash(hash, "wrong_password")
	assert.Error(t, err, "VerifyHash should fail for incorrect password")
}

func TestHash_InvalidCost(t *testing.T) {
	_, err := Hash("secret", 1000) // a too high cost
	assert.Error(t, err, "Expected an error due to invalid cost")
}
