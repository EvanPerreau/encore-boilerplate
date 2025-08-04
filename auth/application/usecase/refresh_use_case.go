package usecase

import (
	"context"
	"slices"

	"encore.app/auth/application/errors"
	"encore.app/auth/application/interfaces"
	"encore.app/auth/domain/entity"
	"encore.app/shared/jwt"
)

type RefreshUseCase struct {
	tokenGenerationService interfaces.TokenGenerationService
}

func NewRefreshUseCase(tokenGenerationService interfaces.TokenGenerationService) *RefreshUseCase {
	return &RefreshUseCase{
		tokenGenerationService: tokenGenerationService,
	}
}

func (r *RefreshUseCase) Execute(ctx context.Context, refreshToken string) (*entity.TokenCouple, error) {
	claims, err := jwt.VerifyToken(refreshToken)
	if err != nil {
		return nil, errors.NewInvalidTokenError(err.Error())
	}
	permissions, err := r.extractPermissions(claims)
	if err != nil {
		return nil, err
	}
	if err := r.checkPermissions(permissions); err != nil {
		return nil, err
	}
	if claims["id"] == nil {
		return nil, errors.NewInvalidTokenError("can't get user id from token")
	}
	userID := claims["id"]

	accessToken, err := r.tokenGenerationService.GenerateAccessToken(userID.(int), []string{})
	if err != nil {
		return nil, err
	}
	rt, err := r.tokenGenerationService.GenerateRefreshToken(userID.(int), []string{})
	if err != nil {
		return nil, err
	}

	return &entity.TokenCouple{
		AccessToken:  accessToken,
		RefreshToken: rt,
	}, nil
}

func (r *RefreshUseCase) extractPermissions(claims map[string]any) ([]string, error) {
	rawPerms, ok := claims["permissions"]
	if !ok {
		return nil, errors.NewInvalidTokenError("permissions missing")
	}
	permInterfaces, ok := rawPerms.([]any)
	if !ok {
		return nil, errors.NewInvalidTokenError("invalid permissions format")
	}

	permissions := make([]string, len(permInterfaces))
	for i, p := range permInterfaces {
		str, ok := p.(string)
		if !ok {
			return nil, errors.NewInvalidTokenError("permission is not a string")
		}
		permissions[i] = str
	}
	return permissions, nil
}

func (r *RefreshUseCase) checkPermissions(permissions []string) error {
	if !slices.Contains(permissions, "refresh") {
		return errors.NewInvalidTokenError("invalid permissions")
	}
	return nil
}
