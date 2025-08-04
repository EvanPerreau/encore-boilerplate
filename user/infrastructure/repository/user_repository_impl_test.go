package repository

import (
	"context"
	"testing"
	"time"

	"encore.app/user/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateUser(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user := &entity.User{
		Username:  "create_user",
		Email:     "create@example.com",
		Password:  "secret",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.CreateUser(ctx, user)
	require.NoError(t, err)
	assert.NotZero(t, user.ID)
}

func TestGetUser(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user := &entity.User{
		Username:  "get_user",
		Email:     "get@example.com",
		Password:  "secret",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.CreateUser(ctx, user)
	require.NoError(t, err)

	fetched, err := repo.GetUser(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, user.Email, fetched.Email)
}

func TestGetUser_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user, err := repo.GetUser(ctx, 999999)
	assert.Nil(t, user)
	assert.Error(t, err)
}

func TestGetUserByEmail(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user := &entity.User{
		Username:  "get_email_user",
		Email:     "byemail@example.com",
		Password:  "secret",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := repo.CreateUser(ctx, user)
	require.NoError(t, err)

	fetched, err := repo.GetUserByEmail(ctx, user.Email)
	require.NoError(t, err)
	assert.Equal(t, user.ID, fetched.ID)
}

func TestGetUserByEmail_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user, err := repo.GetUserByEmail(ctx, "doesnotexist@example.com")
	assert.Nil(t, user)
	assert.Error(t, err)
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user1 := &entity.User{
		Username:  "dup1",
		Email:     "duplicate@example.com",
		Password:  "pass",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	user2 := &entity.User{
		Username:  "dup2",
		Email:     "duplicate@example.com", // same email
		Password:  "pass",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := repo.CreateUser(ctx, user1)
	require.NoError(t, err)

	err = repo.CreateUser(ctx, user2)
	assert.Error(t, err)
}

func TestUpdateUser(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user := &entity.User{
		Username:  "before_update",
		Email:     "update@example.com",
		Password:  "pass",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateUser(ctx, user))

	user.Username = "after_update"
	user.Email = "updated@example.com"
	user.Password = "newpass"
	user.UpdatedAt = time.Now()

	err := repo.UpdateUser(ctx, user)
	require.NoError(t, err)

	fetched, err := repo.GetUser(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "after_update", fetched.Username)
	assert.Equal(t, "updated@example.com", fetched.Email)
}

func TestUpdateUser_InvalidID(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user := &entity.User{
		ID:        999999,
		Username:  "notfound",
		Email:     "none@example.com",
		Password:  "pass",
		UpdatedAt: time.Now(),
	}
	err := repo.UpdateUser(ctx, user)
	assert.NoError(t, err) // UPDATE on invalid ID doesn't return an error
}

func TestDeleteUser(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	user := &entity.User{
		Username:  "todelete",
		Email:     "delete@example.com",
		Password:  "pass",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateUser(ctx, user))

	err := repo.DeleteUser(ctx, user.ID)
	require.NoError(t, err)

	fetched, err := repo.GetUser(ctx, user.ID)
	assert.Nil(t, fetched)
	assert.Error(t, err)
}

func TestDeleteUser_InvalidID(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepositoryImpl()

	err := repo.DeleteUser(ctx, 999999)
	assert.NoError(t, err) // DELETE on invalid ID doesn't return an error
}
