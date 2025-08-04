package usecase

import (
	"context"

	"encore.app/auth/application/errors"
	"encore.app/auth/application/interfaces"
	"encore.app/auth/domain/entity"
	"encore.app/user"
	"encore.app/user/infrastructure/model/input"
)

type RegisterUseCase struct {
	tokenGenerationService interfaces.TokenGenerationService
}

func NewRegisterUseCase(tokenGenerationService interfaces.TokenGenerationService) *RegisterUseCase {
	return &RegisterUseCase{
		tokenGenerationService: tokenGenerationService,
	}
}

func (r *RegisterUseCase) Execute(ctx context.Context, username, email, password string) (*entity.TokenCouple, error) {

	_, error := user.GetUserByEmail(ctx, email)

	if error == nil {
		return nil, errors.NewUserAlreadyExistsError("user already exists")
	}

	err := user.CreateUser(ctx, &input.CreateUserInput{
		Username: username,
		Email:    email,
		Password: password,
	})
	if err != nil {
		return nil, err
	}

	usr, err := user.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	accessToken, err := r.tokenGenerationService.GenerateAccessToken(usr.ID, []string{})
	if err != nil {
		return nil, err
	}

	refreshToken, err := r.tokenGenerationService.GenerateRefreshToken(usr.ID, []string{})
	if err != nil {
		return nil, err
	}

	return &entity.TokenCouple{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
