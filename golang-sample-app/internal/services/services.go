package services

import (
	"context"
	"golang-test/internal/models"
	"golang-test/internal/repository"
	"golang-test/pkg/jwtutil"
)

type Service struct {
	Repo      repository.DBRepository
	TokenRepo jwtutil.TokenRepo
}

type Services interface {
	UserServices
	PropertyServices
}

func NewService(repo repository.DBRepository, tksvc jwtutil.TokenRepo) Services {
	return &Service{
		Repo:      repo,
		TokenRepo: tksvc,
	}
}

type UserServices interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.CreateUserResponse, error)
	ListUser(ctx context.Context, req models.ListUserRequest) (*models.ListUserResponse, error)
	DeleteUser(ctx context.Context, userId int64) (*models.DeleteUserResponse, error)

	Login(ctx context.Context, req models.LoginRequest) (*models.LoginResponse, error)
}

type PropertyServices interface {
	CreateProperty(ctx context.Context, req models.CreatePropertyRequest) (*models.CreatePropertyResponse, error)
	UpdateProperty(ctx context.Context, req models.UpdatePropertyRequest) (*models.UpdatePropertyResponse, error)
}
