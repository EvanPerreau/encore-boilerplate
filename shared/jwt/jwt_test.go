package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"encore.app/shared/secrets"
)

// override secrets.GetSecret (restored after)
func withMockedSecrets(secret, expiration string, fn func()) {
	original := secrets.GetSecret
	secrets.GetSecret = func(key string) string {
		switch key {
		case "JWT_SECRET":
			return secret
		case "JWT_EXPIRATION":
			return expiration
		default:
			return ""
		}
	}
	defer func() { secrets.GetSecret = original }()
	fn()
}

func TestGenerateToken_Success(t *testing.T) {
	withMockedSecrets("my_secret", "10", func() {
		payload := map[string]any{"user_id": 123}
		token, err := GenerateToken(payload)
		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})
}

func TestGenerateToken_EmptySecret(t *testing.T) {
	withMockedSecrets("", "10", func() {
		payload := map[string]any{"user_id": 123}
		token, err := GenerateToken(payload)
		assert.Error(t, err)
		assert.Equal(t, "", token)
	})
}

func TestGenerateToken_InvalidExpiration(t *testing.T) {
	withMockedSecrets("my_secret", "notanumber", func() {
		payload := map[string]any{"user_id": 123}
		token, err := GenerateToken(payload)
		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})
}

func TestVerifyToken_Success(t *testing.T) {
	withMockedSecrets("super_secret", "10", func() {
		payload := map[string]any{"role": "admin"}

		token, err := GenerateToken(payload)
		require.NoError(t, err)

		data, err := VerifyToken(token)
		require.NoError(t, err)
		assert.Equal(t, "admin", data["role"])
	})
}

func TestVerifyToken_EmptySecret(t *testing.T) {
	withMockedSecrets("", "10", func() {
		_, err := VerifyToken("anytoken")
		assert.ErrorContains(t, err, "JWT_SECRET is empty")
	})
}

func TestVerifyToken_InvalidToken(t *testing.T) {
	withMockedSecrets("super_secret", "10", func() {
		_, err := VerifyToken("invalid.token.structure")
		assert.Error(t, err)
	})
}

func TestVerifyToken_MissingDataClaim(t *testing.T) {
	withMockedSecrets("secret", "10", func() {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"exp": time.Now().Add(10 * time.Minute).Unix(),
		})
		signedToken, err := token.SignedString([]byte("secret"))
		require.NoError(t, err)

		data, err := VerifyToken(signedToken)
		assert.Nil(t, data)
		assert.EqualError(t, err, "can't get user data from token")
	})
}
