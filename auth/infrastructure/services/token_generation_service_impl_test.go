package services

import (
	"errors"
	"testing"

	appErr "encore.app/auth/application/errors"
	jwtpkg "encore.app/shared/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAccessToken_Success(t *testing.T) {
	original := jwtpkg.GenerateToken
	defer func() { jwtpkg.GenerateToken = original }()

	var receivedPayload map[string]any
	jwtpkg.GenerateToken = func(payload map[string]any) (string, error) {
		receivedPayload = payload
		return "mocked-access-token", nil
	}

	service := NewTokenGenerationServiceImpl()
	token, err := service.GenerateAccessToken(42, []string{"read"})

	require.NoError(t, err)
	assert.Equal(t, "mocked-access-token", token)

	assert.Contains(t, receivedPayload["permissions"], "access")
	assert.Equal(t, 42, receivedPayload["id"])
}

func TestGenerateAccessToken_Error(t *testing.T) {
	original := jwtpkg.GenerateToken
	defer func() { jwtpkg.GenerateToken = original }()

	jwtpkg.GenerateToken = func(payload map[string]any) (string, error) {
		return "", errors.New("fail")
	}

	service := NewTokenGenerationServiceImpl()
	token, err := service.GenerateAccessToken(42, []string{"read"})

	assert.Empty(t, token)
	var tgErr *appErr.TokenGenerationError
	assert.ErrorAs(t, err, &tgErr)
	assert.Equal(t, "failed to generate access token", tgErr.Message)
}

func TestGenerateRefreshToken_Success(t *testing.T) {
	original := jwtpkg.GenerateToken
	defer func() { jwtpkg.GenerateToken = original }()

	var receivedPayload map[string]any
	jwtpkg.GenerateToken = func(payload map[string]any) (string, error) {
		receivedPayload = payload
		return "mocked-refresh-token", nil
	}

	service := NewTokenGenerationServiceImpl()
	token, err := service.GenerateRefreshToken(42, []string{"read"})

	require.NoError(t, err)
	assert.Equal(t, "mocked-refresh-token", token)

	assert.Contains(t, receivedPayload["permissions"], "refresh")
	assert.Equal(t, 42, receivedPayload["id"])
}

func TestGenerateRefreshToken_Error(t *testing.T) {
	original := jwtpkg.GenerateToken
	defer func() { jwtpkg.GenerateToken = original }()

	jwtpkg.GenerateToken = func(payload map[string]any) (string, error) {
		return "", errors.New("fail")
	}

	service := NewTokenGenerationServiceImpl()
	token, err := service.GenerateRefreshToken(42, []string{"read"})

	assert.Empty(t, token)
	var tgErr *appErr.TokenGenerationError
	assert.ErrorAs(t, err, &tgErr)
	assert.Equal(t, "failed to generate refresh token", tgErr.Message)
}
