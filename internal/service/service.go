package service

import (
	"context"
	"errors"
	"go-gorm-clean-api/internal/domain"
	"go-gorm-clean-api/internal/repository"

	"github.com/google/uuid"
)

type VideoService interface {
	Create(ctx context.Context, video *domain.Video) error
	FindAll(ctx context.Context, limit, offset int) ([]domain.Video, error)
	FindByID(ctx context.Context, id uint) (*domain.Video, error)
	Update(ctx context.Context, video *domain.Video) error
	Delete(ctx context.Context, id uint) error
}
type videoService struct {
	repo repository.VideoRepository
}

func NewVideoService(r repository.VideoRepository) VideoService {
	return &videoService{repo: r}

}
func (s *videoService) Create(ctx context.Context, video *domain.Video) error {
	if video.Tittle == "" {
		return errors.New("Video title is required")

	}
	if video.URL == "" {
		return errors.New(" video url is required")
	}
	return s.repo.Create(ctx, video)
}
func (s *videoService) FindAll(ctx context.Context, limit, offset int) ([]domain.Video, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.FindAll(ctx, limit, offset)
}
func (s *videoService) FindByID(ctx context.Context, id uint) (*domain.Video, error) {
	return s.repo.FindByID(ctx, id)
}
func (s *videoService) Update(ctx context.Context, video *domain.Video) error {
	if video.Id == uuid.Nil {
		return errors.New(" video id is required")
	}
	return s.repo.Update(ctx, video)
}
func (s *videoService) Delete(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New(" video id is required")
	}
	return s.repo.Delete(ctx, id)
}
