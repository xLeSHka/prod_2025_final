package config

import (
	"errors"
	"fmt"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ServerPort       int    `env:"SERVER_PORT" env-default:"8090"`
	ServerHost       string `env:"SERVER_HOST" env-default:"0.0.0.0"`
	PostgresUser     string `env:"POSTGRES_USER" env-default:"root"`
	PostgresPassword string `env:"POSTGRES_PASSWORD" env-default:"123"`
	PostgresDB       string `env:"POSTGRES_DB" env-default:"testdatabase"`
	PostgresPort     int    `env:"POSTGRES_PORT" env-default:"5432"`
	PostgresHost     string `env:"POSTGRES_HOST" env-default:"localhost"`
	//RedisHost     string `env:"REDIS_HOST" env-default:"redis"`
	//RedisPort     int    `env:"REDIS_PORT" env-default:"6379"`
	MinioHost     string `env:"MINIO_HOST" env-default:"localhost"`
	MinioPort     int    `env:"MINIO_PORT" env-default:"9000"`
	BucketName    string `env:"MINIO_BUCKET_NAME" env-default:"testbucket"`
	MinioUser     string `env:"MINIO_ROOT_USER" env-default:"cooluser"`
	MinioPassword string `env:"MINIO_ROOT_PASSWORD" env-default:"minio123"`
	API_KEY       string `env:"API_KEY"`
	BOT_API_TOKEN string `env:"BOT_API_TOKEN"`
}

var ErrReadEnv = errors.New("config: failed read env")

func New() (Config, error) {
	cfg := Config{}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return cfg, fmt.Errorf("%w, error: %w", ErrReadEnv, err)
	}
	return cfg, nil
}
