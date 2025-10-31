package minio

import (
	"context"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/xLeSHka/prod_2025_final/internal/pkg/config"
)

func New(config config.Config) (*minio.Client, error) {
	address := fmt.Sprintf("%s:%d", config.MinioHost, config.MinioPort)

	client, err := minio.New(address, &minio.Options{
		Creds:  credentials.NewStaticV4(config.MinioUser, config.MinioPassword, ""),
		Secure: false,
	})
	if err != nil {
		return nil, err
	}
	exists, err := client.BucketExists(context.Background(), config.BucketName)
	if err != nil {
		return nil, err
	}
	if exists {
		return client, nil
	}
	err = client.MakeBucket(context.Background(), config.BucketName, minio.MakeBucketOptions{})
	if err != nil {
		return nil, err
	}
	return client, nil
}
