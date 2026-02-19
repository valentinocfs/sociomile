package usecase

import (
	"context"
	"errors"
	"sociomile-backend/internal/config"
	"sociomile-backend/internal/entity"
	"sociomile-backend/internal/repository"
	"sociomile-backend/pkg/auth"
)

type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (string, *entity.User, error)
	Register(ctx context.Context, user *entity.User) error
}

type authUseCase struct {
	userRepo repository.UserRepository
	cfg      *config.Config
}

func NewAuthUseCase(userRepo repository.UserRepository, cfg *config.Config) AuthUseCase {
	return &authUseCase{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (u *authUseCase) Login(ctx context.Context, email, password string) (string, *entity.User, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", nil, err
	}

	if !auth.CheckPasswordHash(password, user.Password) {
		return "", nil, errors.New("invalid credentials")
	}

	token, err := auth.GenerateToken(user.ID, user.Email, user.Role, user.TenantID, u.cfg.JWTSecret)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (u *authUseCase) Register(ctx context.Context, user *entity.User) error {
	hashedPassword, err := auth.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	return u.userRepo.Create(ctx, user)
}
