package service

import (
	"context"
	"errors"
	"math"
	"strings"

	"lab8/internal/model"
	"lab8/internal/repository"
	"lab8/internal/validator"
)

var (
	ErrNotFound       = repository.ErrNotFound
	ErrEmailConflict   = repository.ErrEmailAlreadyExists
	ErrValidation     = errors.New("validation failed")
	ErrInvalidID      = errors.New("invalid user id")
)

type UserService interface {
	CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.User, error)
	GetUserByID(ctx context.Context, id int64) (*model.User, error)
	GetUsers(ctx context.Context, filter model.UserFilter, pagination model.Pagination) (*model.PaginatedResponse[model.User], error)
	UpdateUser(ctx context.Context, id int64, req model.UpdateUserRequest) (*model.User, error)
	DeleteUser(ctx context.Context, id int64) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.User, error) {
	if valErrs := validator.ValidateCreateUser(&req); valErrs.HasErrors() {
		return nil, &ServiceValidationError{Errors: valErrs}
	}

	user := &model.User{
		Name:  strings.TrimSpace(req.Name),
		Email: strings.TrimSpace(strings.ToLower(req.Email)),
		Age:   req.Age,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}
	return s.repo.GetByID(ctx, id)
}

func (s *userService) GetUsers(ctx context.Context, filter model.UserFilter, pagination model.Pagination) (*model.PaginatedResponse[model.User], error) {
	if valErrs := validator.ValidateFilter(&filter); valErrs.HasErrors() {
		return nil, &ServiceValidationError{Errors: valErrs}
	}

	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.Limit <= 0 {
		pagination.Limit = 10
	} else if pagination.Limit > 100 {
		pagination.Limit = 100
	}

	users, total, err := s.repo.GetAll(ctx, filter, pagination)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(pagination.Limit)))
	}

	return &model.PaginatedResponse[model.User]{
		Data:       users,
		Total:      total,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalPages: totalPages,
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int64, req model.UpdateUserRequest) (*model.User, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}

	if valErrs := validator.ValidateUpdateUser(&req); valErrs.HasErrors() {
		return nil, &ServiceValidationError{Errors: valErrs}
	}

	if req.Email != nil {
		normalized := strings.TrimSpace(strings.ToLower(*req.Email))
		req.Email = &normalized
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		req.Name = &trimmed
	}

	return s.repo.Update(ctx, id, req)
}

func (s *userService) DeleteUser(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}
	return s.repo.Delete(ctx, id)
}

type ServiceValidationError struct {
	Errors validator.ValidationErrors
}

func (e *ServiceValidationError) Error() string {
	return e.Errors.Error()
}
