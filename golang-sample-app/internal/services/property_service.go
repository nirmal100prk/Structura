package services

import (
	"context"
	"golang-test/internal/models"
)

func (s *Service) CreateProperty(ctx context.Context, req models.CreatePropertyRequest) (*models.CreatePropertyResponse, error) {
	return s.Repo.CreateProperty(ctx, req)
}

func (s *Service) UpdateProperty(ctx context.Context, req models.UpdatePropertyRequest) (*models.UpdatePropertyResponse, error) {
	return s.Repo.UpdateProperty(ctx, req)
}
