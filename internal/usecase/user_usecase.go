package usecase

import (
	"context"
	"errors"

	"data-server/internal/domain/entity"
	"data-server/internal/domain/repository"
	"data-server/internal/security"
)

var (
	ErrInvalidUser        = errors.New("invalid user data")
	ErrEmailRequired      = errors.New("email is required")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrPasswordRequired   = errors.New("password is required")
)

type UserUseCase interface {
	Signup(ctx context.Context, user *entity.User) error
	Login(ctx context.Context, email, password string) (*entity.User, error)
}

type userUseCase struct {
	userRepo repository.UserRepository
}

func NewUserUseCase(userRepo repository.UserRepository) UserUseCase {
	return &userUseCase{
		userRepo: userRepo,
	}
}

func (u *userUseCase) Signup(ctx context.Context, user *entity.User) error {
	if user.Email == "" {
		return ErrEmailRequired
	}
	if user.Password == "" {
		return ErrInvalidUser
	}
	return u.userRepo.Create(ctx, user)
}

func (u *userUseCase) Login(ctx context.Context, email, password string) (*entity.User, error) {
	if email == "" {
		return nil, ErrEmailRequired
	}
	if password == "" {
		return nil, ErrPasswordRequired
	}

	user, err := u.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !security.CheckPassword(password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}
