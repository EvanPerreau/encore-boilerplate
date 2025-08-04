package auth

import (
	"context"

	"encore.app/auth/application/errors"
	"encore.app/auth/application/usecase"
	"encore.app/auth/infrastructure/model/input"
	"encore.app/auth/infrastructure/model/output"
	"encore.app/auth/infrastructure/services"
	"encore.dev/beta/errs"
)

//encore:service
type AuthService struct {
	loginUseCase    *usecase.LoginUseCase
	registerUseCase *usecase.RegisterUseCase
	refreshUseCase  *usecase.RefreshUseCase
}

func initAuthService() (*AuthService, error) {
	return &AuthService{
		loginUseCase:    usecase.NewLoginUseCase(services.NewTokenGenerationServiceImpl()),
		registerUseCase: usecase.NewRegisterUseCase(services.NewTokenGenerationServiceImpl()),
		refreshUseCase:  usecase.NewRefreshUseCase(services.NewTokenGenerationServiceImpl()),
	}, nil
}

//====== Public Endpoints ======

//encore:api public method=POST path=/public/auth/login
func (s *AuthService) Login(ctx context.Context, input *input.LoginInput) (*output.TokenOutput, error) {
	tokenCouple, err := s.loginUseCase.Execute(ctx, input.Email, input.Password)
	if err != nil {
		return nil, handleError(err)
	}
	return &output.TokenOutput{
		AccessToken:  tokenCouple.AccessToken,
		RefreshToken: tokenCouple.RefreshToken,
	}, nil
}

//encore:api public method=POST path=/public/auth/register
func (s *AuthService) Register(ctx context.Context, input *input.RegisterInput) (*output.TokenOutput, error) {
	tokenCouple, err := s.registerUseCase.Execute(ctx, input.Username, input.Email, input.Password)
	if err != nil {
		return nil, handleError(err)
	}
	return &output.TokenOutput{
		AccessToken:  tokenCouple.AccessToken,
		RefreshToken: tokenCouple.RefreshToken,
	}, nil
}

//encore:api public method=POST path=/public/auth/refresh/:refreshToken
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*output.TokenOutput, error) {
	tokenCouple, err := s.refreshUseCase.Execute(ctx, refreshToken)
	if err != nil {
		return nil, handleError(err)
	}
	return &output.TokenOutput{
		AccessToken:  tokenCouple.AccessToken,
		RefreshToken: tokenCouple.RefreshToken,
	}, nil
}

// ====== Private Methods ======
func handleError(err error) error {
	if errors.IsUserNotFoundError(err) {
		return &errs.Error{
			Code:    errs.NotFound,
			Message: "user not found",
		}
	}
	if errors.IsUserAlreadyExistsError(err) {
		return &errs.Error{
			Code:    errs.AlreadyExists,
			Message: "user already exists",
		}
	}
	if errors.IsPasswordVerificationError(err) {
		return &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "invalid credentials",
		}
	}
	if errors.IsTokenGenerationError(err) {
		return &errs.Error{
			Code:    errs.Internal,
			Message: "failed to generate access token",
		}
	}
	if errors.IsInvalidTokenError(err) {
		return &errs.Error{
			Code:    errs.Unauthenticated,
			Message: "invalid token",
		}
	}
	return &errs.Error{
		Code:    errs.Internal,
		Message: "internal error",
	}
}
