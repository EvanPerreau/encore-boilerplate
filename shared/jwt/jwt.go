package jwt

import (
	"errors"
	"strconv"
	"time"

	"encore.app/shared/secrets"
	"github.com/golang-jwt/jwt/v5"
)

// generate jwt token with payload
var GenerateToken = func(payload map[string]any) (string, error) {
	secretKey := []byte(secrets.GetSecret("JWT_SECRET"))
	if len(secretKey) == 0 {
		return "", errors.New("JWT_SECRET is empty")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"data": payload,
		"exp":  time.Now().Add(getJWTExpiration()).Unix(),
	})

	return token.SignedString(secretKey)
}

var getJWTExpiration = func() time.Duration {
	expiration, err := strconv.Atoi(secrets.GetSecret("JWT_EXPIRATION"))
	if err != nil {
		return 0
	}
	return time.Duration(expiration) * time.Minute
}

// verify jwt token
var VerifyToken = func(token string) (map[string]any, error) {
	secretKey := []byte(secrets.GetSecret("JWT_SECRET"))
	if len(secretKey) == 0 {
		return nil, errors.New("JWT_SECRET is empty")
	}

	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	data, ok := parsedToken.Claims.(jwt.MapClaims)["data"]
	if !ok {
		return nil, errors.New("can't get user data from token")
	}

	return data.(map[string]any), nil
}
