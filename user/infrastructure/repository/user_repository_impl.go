package repository

import (
	"context"

	"encore.app/user/application/interfaces"
	"encore.app/user/domain/entity"
	"encore.app/user/infrastructure/database"
	"encore.dev/storage/sqldb"
)

type UserRepositoryImpl struct {
	sqldb *sqldb.Database
}

func NewUserRepositoryImpl() interfaces.UserRepository {
	return &UserRepositoryImpl{
		sqldb: database.GetUserDb(),
	}
}

func (s *UserRepositoryImpl) GetUser(ctx context.Context, id int) (*entity.User, error) {
	sql := "SELECT id, username, email, password, created_at, updated_at FROM users WHERE id = $1"
	row := s.sqldb.QueryRow(ctx, sql, id)

	user := &entity.User{}
	if err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return user, nil

}

func (s *UserRepositoryImpl) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	sql := "SELECT id, username, email, password, created_at, updated_at FROM users WHERE email = $1"
	row := s.sqldb.QueryRow(ctx, sql, email)

	user := &entity.User{}
	if err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserRepositoryImpl) CreateUser(ctx context.Context, user *entity.User) error {
	sql := `INSERT INTO users (username, email, password, created_at, updated_at) 
	VALUES ($1, $2, $3, $4, $5) RETURNING id`
	row := s.sqldb.QueryRow(ctx, sql, user.Username, user.Email, user.Password, user.CreatedAt, user.UpdatedAt)

	if err := row.Scan(&user.ID); err != nil {
		return err
	}
	return nil
}

func (s *UserRepositoryImpl) UpdateUser(ctx context.Context, user *entity.User) error {
	sql := `UPDATE users SET username = $1, email = $2, password = $3, updated_at = $4 WHERE id = $5`
	_, err := s.sqldb.Exec(ctx, sql, user.Username, user.Email, user.Password, user.UpdatedAt, user.ID)
	return err
}

func (s *UserRepositoryImpl) DeleteUser(ctx context.Context, id int) error {
	sql := `DELETE FROM users WHERE id = $1`
	_, err := s.sqldb.Exec(ctx, sql, id)
	return err
}
