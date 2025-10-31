package repository

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/xLeSHka/prod_2025_final/internal/models"
	config2 "github.com/xLeSHka/prod_2025_final/internal/pkg/config"
	"go.uber.org/zap"
)

type MinioRepository struct {
	MC  *minio.Client
	BN  string
	Log *zap.Logger
}

func NewMinioRepository(mc *minio.Client, config config2.Config, log *zap.Logger) *MinioRepository {
	return &MinioRepository{mc, config.BucketName, log}
}
func (r *MinioRepository) UploadImage(file *models.File, campaignID uuid.UUID) (string, error) {
	err := r.MC.RemoveObject(context.Background(), r.BN, file.Filename, minio.RemoveObjectOptions{})
	if err != nil {
		return "", err
	}
	_, err = r.MC.PutObject(context.Background(), r.BN, file.Filename, file.File, file.Size, minio.PutObjectOptions{ContentType: file.Mimetype})
	if err != nil {
		return "", fmt.Errorf("MinioRepository.UploadImage: failed upload image, %w", err)
	}
	return file.Filename, nil
}
func (r *MinioRepository) GetImage(imageURL string) (*minio.Object, int64, error) {

	obj, err := r.MC.GetObject(context.Background(), r.BN, imageURL, minio.GetObjectOptions{})
	if err != nil {
		return nil, 0, fmt.Errorf("MinioRepository.GetImage: failed get image, %w", err)
	}
	stat, err := obj.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("MinioRepository.GetImage: failed get image, %w", err)
	}
	return obj, stat.Size, nil
}
func (r *MinioRepository) DeleteImage(imageURL string) error {

	err := r.MC.RemoveObject(context.Background(), r.BN, imageURL, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("MinioRepository.DeleteImage: failed delete image, %w", err)
	}

	return nil
}
