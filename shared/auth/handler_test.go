package auth

import (
	"context"
	"errors"
	"testing"

	"encore.app/shared/jwt"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthHandler_Success(t *testing.T) {
	original := jwt.VerifyToken
	defer func() { jwt.VerifyToken = original }()

	jwt.VerifyToken = func(token string) (map[string]any, error) {
		return map[string]any{"id": "user-123"}, nil
	}

	uid, err := AuthHandler(context.Background(), "valid.token")
	require.NoError(t, err)
	assert.Equal(t, auth.UID("user-123"), uid)
}

func TestAuthHandler_InvalidToken(t *testing.T) {
	original := jwt.VerifyToken
	defer func() { jwt.VerifyToken = original }()

	jwt.VerifyToken = func(token string) (map[string]any, error) {
		return nil, errors.New("invalid token")
	}

	uid, err := AuthHandler(context.Background(), "bad.token")
	assert.Empty(t, uid)

	e, ok := err.(*errs.Error)
	require.True(t, ok)
	assert.Equal(t, errs.Unauthenticated, e.Code)
	assert.Equal(t, "invalid token", e.Message)
}

func TestAuthHandler_MissingID(t *testing.T) {
	original := jwt.VerifyToken
	defer func() { jwt.VerifyToken = original }()

	jwt.VerifyToken = func(token string) (map[string]any, error) {
		return map[string]any{"email": "test@example.com"}, nil
	}

	uid, err := AuthHandler(context.Background(), "no.id.token")
	assert.Empty(t, uid)

	e, ok := err.(*errs.Error)
	require.True(t, ok)
	assert.Equal(t, errs.Unauthenticated, e.Code)
	assert.Equal(t, "can't get user id from token", e.Message)
}
