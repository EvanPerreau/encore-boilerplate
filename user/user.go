package user

import (
	"context"

	"encore.app/shared/utils"
	"encore.app/user/application/interfaces"
	"encore.app/user/domain/entity"
	"encore.app/user/infrastructure/model/input"
	"encore.app/user/infrastructure/model/output"
	"encore.app/user/infrastructure/repository"
	"encore.dev/beta/errs"
)

//encore:service
type UserService struct {
	repo interfaces.UserRepository
}

func initUserService() (*UserService, error) {
	return &UserService{
		repo: repository.NewUserRepositoryImpl(),
	}, nil
}

//====== Private Endpoints ======

//encore:api private method=GET path=/private/users/by-id/:id
func (s *UserService) GetUser(ctx context.Context, id int) (*output.UserPrivateOutput, error) {
	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}
	return output.NewUserPrivateOutput(user), nil
}

//encore:api private method=GET path=/private/users/by-email/:email
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*output.UserPrivateOutput, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return output.NewUserPrivateOutput(user), nil
}

//encore:api private method=POST path=/private/users
func (s *UserService) CreateUser(ctx context.Context, input *input.CreateUserInput) error {
	hashedPassword, err := utils.Hash(input.Password)
	if err != nil {
		return &errs.Error{
			Code:    errs.Internal,
			Message: "failed to hash password",
		}
	}
	return s.repo.CreateUser(ctx, entity.NewUser(input.Username, input.Email, hashedPassword))
}

//encore:api private method=PUT path=/private/users
func (s *UserService) UpdateUser(ctx context.Context, input *input.UpdateUserInput) error {
	user, err := s.repo.GetUser(ctx, input.ID)
	if err != nil {
		return &errs.Error{
			Code:    errs.NotFound,
			Message: "user not found",
		}
	}
	hashedPassword, err := utils.Hash(*input.Password)
	if err != nil {
		return &errs.Error{
			Code:    errs.Internal,
			Message: "failed to hash password",
		}
	}
	user.Update(input.Username, input.Email, &hashedPassword)
	return s.repo.UpdateUser(ctx, user)
}

//encore:api private method=DELETE path=/private/users/:id
func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	return s.repo.DeleteUser(ctx, id)
}

//====== Public Endpoints ======

//====== Auth Endpoints ========
