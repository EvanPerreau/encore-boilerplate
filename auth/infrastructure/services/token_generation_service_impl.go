package services

import (
	"encore.app/auth/application/errors"
	"encore.app/auth/application/interfaces"
	"encore.app/shared/jwt"
)

type TokenGenerationServiceImpl struct {
}

func NewTokenGenerationServiceImpl() interfaces.TokenGenerationService {
	return &TokenGenerationServiceImpl{}
}

func (t *TokenGenerationServiceImpl) GenerateAccessToken(userID int, permissions []string) (string, error) {
	permissions = append(permissions, "access")
	accessToken, err := jwt.GenerateToken(map[string]any{"id": userID, "permissions": permissions})
	if err != nil {
		return "", errors.NewTokenGenerationError("failed to generate access token")
	}
	return accessToken, nil
}

func (t *TokenGenerationServiceImpl) GenerateRefreshToken(userID int, permissions []string) (string, error) {
	permissions = append(permissions, "refresh")
	refreshToken, err := jwt.GenerateToken(map[string]any{"id": userID, "permissions": permissions})
	if err != nil {
		return "", errors.NewTokenGenerationError("failed to generate refresh token")
	}
	return refreshToken, nil
}
