package repository

import (
	"context"
	"errors"

	"lab8/internal/model"
)

var (
	ErrNotFound           = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("user with this email already exists")
)

// UserRepository defines the persistence methods for User entities.
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int64) (*model.User, error)
	GetAll(ctx context.Context, filter model.UserFilter, pagination model.Pagination) ([]model.User, int64, error)
	Update(ctx context.Context, id int64, req model.UpdateUserRequest) (*model.User, error)
	Delete(ctx context.Context, id int64) error
	Close() error
}
