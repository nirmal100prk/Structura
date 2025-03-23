package services_test

import (
	"context"
	"errors"
	"golang-test/internal/models"
	"golang-test/internal/services"
	repository_mock "golang-test/test/internal/repository"
	jwtutil_test "golang-test/test/pkg/jwtutil"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProperty(t *testing.T) {
	mockDBRepository := repository_mock.NewDBRepository(t)
	mockJwtRepo := jwtutil_test.NewTokenRepo(t)
	svc := services.NewService(mockDBRepository, mockJwtRepo)

	t.Run("success", func(t *testing.T) {

		req := models.CreatePropertyRequest{
			Description: "test",
		}
		mockDBRepository.On("CreateProperty", context.Background(), req).Return(&models.CreatePropertyResponse{
			Success: true,
		}, nil).Once()

		resp, err := svc.CreateProperty(context.Background(), req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, true, resp.Success)
		mockDBRepository.AssertExpectations(t)
	})

	t.Run("error", func(t *testing.T) {

		req := models.CreatePropertyRequest{
			Description: "test",
		}
		mockDBRepository.On("CreateProperty", context.Background(), req).Return(&models.CreatePropertyResponse{
			Success: false,
		}, errors.New("error")).Once()

		resp, err := svc.CreateProperty(context.Background(), req)

		assert.Error(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, false, resp.Success)
		mockDBRepository.AssertExpectations(t)
	})
}
