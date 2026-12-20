package storage

import (
	"fmt"
	"os"
	"strings"
)

// NewManagerFromEnv builds a Storage Manager based on environment variables.
func NewManagerFromEnv() (*Manager, error) {
	diskType := getEnv("STORAGE_DISK", "local")

	switch strings.ToLower(diskType) {
	case "local":
		root := getEnv("STORAGE_LOCAL_ROOT", "./storage/app")
		baseURL := getEnv("STORAGE_LOCAL_URL", "http://localhost:8080/storage")

		disk, err := NewLocalDisk(root, baseURL)
		if err != nil {
			return nil, fmt.Errorf("failed to init local disk: %w", err)
		}
		return NewManager(disk), nil

	case "s3":
		cfg := S3Config{
			Region:          getEnv("AWS_REGION", "us-east-1"),
			Bucket:          getEnv("AWS_BUCKET", ""),
			BaseURL:         getEnv("AWS_URL", ""),
			Endpoint:        getEnv("AWS_ENDPOINT", ""), // For MinIO/R2
			AccessKeyID:     getEnv("AWS_ACCESS_KEY_ID", ""),
			SecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
		}

		if cfg.Bucket == "" {
			return nil, fmt.Errorf("AWS_BUCKET is required for S3 disk")
		}

		disk, err := NewS3Disk(cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to init S3 disk: %w", err)
		}
		return NewManager(disk), nil

	default:
		return nil, fmt.Errorf("unsupported STORAGE_DISK: %s", diskType)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
