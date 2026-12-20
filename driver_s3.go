package storage

import (
	"bytes"
	"context"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Disk struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
	baseURL string
}

type S3Config struct {
	Region          string
	Bucket          string
	BaseURL         string // Optional: Custom CDN or bucket URL
	Endpoint        string // Optional: For MinIO, R2, Spaces
	AccessKeyID     string
	SecretAccessKey string
}

func NewS3Disk(cfg S3Config) (*S3Disk, error) {
	// We use a custom resolver if an Endpoint (like MinIO/R2) is provided
	var customResolver aws.EndpointResolverWithOptionsFunc
	if cfg.Endpoint != "" {
		customResolver = func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			return aws.Endpoint{
				URL:               cfg.Endpoint,
				SigningRegion:     cfg.Region,
				HostnameImmutable: true,
			}, nil
		}
	}

	awsCfg := aws.Config{
		Region: cfg.Region,
		Credentials: aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
			return aws.Credentials{
				AccessKeyID:     cfg.AccessKeyID,
				SecretAccessKey: cfg.SecretAccessKey,
			}, nil
		}),
	}

	if customResolver != nil {
		awsCfg.EndpointResolverWithOptions = customResolver
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			o.UsePathStyle = true // Required for MinIO and many S3-compatible services
		}
	})

	return &S3Disk{
		client:  client,
		presign: s3.NewPresignClient(client),
		bucket:  cfg.Bucket,
		baseURL: cfg.BaseURL,
	}, nil
}

func (d *S3Disk) Put(ctx context.Context, path string, contents []byte) error {
	_, err := d.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(path),
		Body:   bytes.NewReader(contents),
	})
	return err
}

func (d *S3Disk) PutReader(ctx context.Context, path string, reader io.Reader) error {
	_, err := d.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(path),
		Body:   reader,
	})
	return err
}

func (d *S3Disk) Get(ctx context.Context, path string) ([]byte, error) {
	resp, err := d.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(path),
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (d *S3Disk) GetReader(ctx context.Context, path string) (io.ReadCloser, error) {
	resp, err := d.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(path),
	})
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (d *S3Disk) Delete(ctx context.Context, path string) error {
	_, err := d.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(path),
	})
	return err
}

func (d *S3Disk) Exists(ctx context.Context, path string) (bool, error) {
	_, err := d.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(path),
	})
	if err != nil {
		// Check if it's a "Not Found" error
		// (AWS SDK v2 returns specific error types, but checking string is a safe fallback)
		if strings.Contains(err.Error(), "NotFound") || strings.Contains(err.Error(), "404") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (d *S3Disk) URL(path string) string {
	if d.baseURL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimRight(d.baseURL, "/"), strings.TrimLeft(path, "/"))
	}
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", d.bucket, d.client.Options().Region, path)
}

// TemporaryURL generates a pre-signed URL valid for the specified duration.
func (d *S3Disk) TemporaryURL(ctx context.Context, path string, expiration time.Duration) (string, error) {
	req, err := d.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(path),
	}, s3.WithPresignExpires(expiration))

	if err != nil {
		return "", err
	}
	return req.URL, nil
}

// Add these methods to the S3Disk struct in driver_s3.go

func (d *S3Disk) Mkdir(ctx context.Context, path string) error {
	// Ensure path ends with a slash
	dirPath := strings.TrimRight(path, "/") + "/"

	// Create a zero-byte object to simulate a directory
	_, err := d.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(d.bucket),
		Key:    aws.String(dirPath),
		Body:   bytes.NewReader([]byte{}),
	})
	return err
}

func (d *S3Disk) DeleteDir(ctx context.Context, path string) error {
	dirPath := strings.TrimRight(path, "/") + "/"

	// List all objects with this prefix
	paginator := s3.NewListObjectsV2Paginator(d.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(d.bucket),
		Prefix: aws.String(dirPath),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return err
		}

		if len(page.Contents) == 0 {
			break
		}

		// Build batch delete request
		var objects []types.ObjectIdentifier
		for _, obj := range page.Contents {
			objects = append(objects, types.ObjectIdentifier{Key: obj.Key})
		}

		_, err = d.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(d.bucket),
			Delete: &types.Delete{Objects: objects},
		})
		if err != nil {
			return err
		}
	}

	return nil
}
