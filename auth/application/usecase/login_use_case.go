package usecase

import (
	"context"

	"encore.app/auth/application/errors"
	"encore.app/auth/application/interfaces"
	"encore.app/auth/domain/entity"
	"encore.app/shared/utils"
	"encore.app/user"
)

type LoginUseCase struct {
	tokenGenerationService interfaces.TokenGenerationService
}

func NewLoginUseCase(tokenGenerationService interfaces.TokenGenerationService) *LoginUseCase {
	return &LoginUseCase{
		tokenGenerationService: tokenGenerationService,
	}
}

func (l *LoginUseCase) Execute(ctx context.Context, email, password string) (*entity.TokenCouple, error) {
	user, err := user.GetUserByEmail(ctx, email)

	if err != nil {
		return nil, errors.NewUserNotFoundError("user not found")
	}

	if err := utils.VerifyHash(user.Password, password); err != nil {
		return nil, errors.NewPasswordVerificationError("invalid credentials")
	}

	accessToken, err := l.tokenGenerationService.GenerateAccessToken(user.ID, []string{})
	if err != nil {
		return nil, err
	}

	refreshToken, err := l.tokenGenerationService.GenerateRefreshToken(user.ID, []string{})
	if err != nil {
		return nil, err
	}

	return &entity.TokenCouple{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
