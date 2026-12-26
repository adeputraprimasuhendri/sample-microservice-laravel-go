package services

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	S3     *s3.Client
	Bucket string
}

func New(env *config.Env, app *laravel.App) Services {
	endpoint := env.String("RUSTFS_ENDPOINT", "http://rustfs:9000")
	accessKey := env.String("RUSTFS_ACCESS_KEY")
	secretKey := env.String("RUSTFS_SECRET_KEY")
	bucket := env.String("RUSTFS_BUCKET", "media")
	region := env.String("RUSTFS_REGION", "us-east-1")

	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(endpoint),
		Region:       region,
		Credentials:  credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		UsePathStyle: true,
	})

	return Services{
		S3:     client,
		Bucket: bucket,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func (s *Services) Upload(ctx context.Context, key string, body io.Reader, contentType string, size int64) error {
	_, err := s.S3.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.Bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	})
	if err != nil {
		return fmt.Errorf("s3 upload: %w", err)
	}
	return nil
}

func (s *Services) Delete(ctx context.Context, key string) error {
	_, err := s.S3.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("s3 delete: %w", err)
	}
	return nil
}

func (s *Services) GetObject(ctx context.Context, key string) (*s3.GetObjectOutput, error) {
	out, err := s.S3.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("s3 get object: %w", err)
	}
	return out, nil
}

func (s *Services) PresignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	presigner := s3.NewPresignClient(s.S3)
	req, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expires))
	if err != nil {
		return "", fmt.Errorf("s3 presign: %w", err)
	}
	return req.URL, nil
}

func (s *Services) EnsureBucket(ctx context.Context) error {
	_, err := s.S3.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.Bucket),
	})
	if err != nil {
		_, err = s.S3.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(s.Bucket),
		})
		if err != nil {
			return fmt.Errorf("s3 create bucket: %w", err)
		}
	}
	return nil
}
