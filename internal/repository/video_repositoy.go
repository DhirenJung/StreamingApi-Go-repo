package repository

import (
	"context"
	"fmt"
	"go-gorm-clean-api/internal/domain"

	"gorm.io/gorm"
)

type VideoRepository interface {
	Create(ctx context.Context, video *domain.Video) error
	FindAll(ctx context.Context, limit, offset int) ([]domain.Video, error)
	FindByID(ctx context.Context, id uint) (*domain.Video, error)
	Update(ctx context.Context, video *domain.Video) error
	Delete(ctx context.Context, id uint) error
}
type VideoRepo struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) VideoRepository {
	return &VideoRepo{db: db}

}
func (r *VideoRepo) Create(ctx context.Context, video *domain.Video) error {
	err := r.db.WithContext(ctx).Create(video).Error
	if err != nil {
		return fmt.Errorf("failed to create video :%w", err)

	}
	return nil
}
func (r *VideoRepo) FindAll(ctx context.Context, limit, offset int) ([]domain.Video, error) {
	var videos []domain.Video
	if limit <= 0 {
		limit = 10
	}
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Find(&videos).Error
	if err != nil {
		return nil, fmt.Errorf(" failed to fetch video :%w", err)
	}
	return videos, nil
}
func (r *VideoRepo) FindByID(ctx context.Context, id uint) (*domain.Video, error) {
	var video domain.Video
	err := r.db.WithContext(ctx).First(&video, id).Error
	if err != nil {
		return nil, fmt.Errorf("cant find the video: %w", err)
	}
	return &video, nil
}
func (r *VideoRepo) Update(ctx context.Context, video *domain.Video) error {
	err := r.db.WithContext(ctx).Save(video).Error
	if err != nil {
		return fmt.Errorf("cant update :%w", err)
	}
	return nil
}
func (r *VideoRepo) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&domain.Video{}, id).Error
	if err != nil {
		return fmt.Errorf("cant delete:%w", err)

	}
	return nil
}
