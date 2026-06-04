package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nicofx/e-procurement/backend/pkg/config"
)

const (
	// MinSignedURLExpiry is the minimum allowed signed URL expiration.
	MinSignedURLExpiry = 5 * time.Minute
	// MaxSignedURLExpiry is the maximum allowed signed URL expiration.
	MaxSignedURLExpiry = 60 * time.Minute
	// DefaultSignedURLExpiry is the default signed URL expiration.
	DefaultSignedURLExpiry = 15 * time.Minute
)

// StorageBackend defines the interface for file storage operations.
// Both S3Client and LocalClient implement this interface.
type StorageBackend interface {
	Upload(ctx context.Context, key string, reader io.Reader, contentType string) error
	Download(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	GenerateSignedURL(ctx context.Context, key string, expiry time.Duration) (string, error)
	HealthCheck(ctx context.Context) error
}

// Client wraps the AWS S3 client for file operations.
// Implements StorageBackend interface.
type Client struct {
	s3Client       *s3.Client
	presignClient  *s3.PresignClient
	bucket         string
	signedURLExpiry time.Duration
}

// Compile-time check that Client implements StorageBackend.
var _ StorageBackend = (*Client)(nil)

// NewClient creates a new S3-compatible storage client from the given configuration.
func NewClient(cfg config.S3Config) (*Client, error) {
	resolver := aws.EndpointResolverWithOptionsFunc(
		func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			return aws.Endpoint{
				URL:               cfg.Endpoint,
				HostnameImmutable: cfg.ForcePathStyle,
			}, nil
		},
	)

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(cfg.Region),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		),
		awsconfig.WithEndpointResolverWithOptions(resolver),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	s3Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.ForcePathStyle
	})

	expiry := cfg.SignedURLExpiry
	if expiry == 0 {
		expiry = DefaultSignedURLExpiry
	}

	return &Client{
		s3Client:       s3Client,
		presignClient:  s3.NewPresignClient(s3Client),
		bucket:         cfg.Bucket,
		signedURLExpiry: expiry,
	}, nil
}

// Upload uploads a file to S3 with the given key and content type.
func (c *Client) Upload(ctx context.Context, key string, reader io.Reader, contentType string) error {
	input := &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(key),
		Body:        reader,
		ContentType: aws.String(contentType),
	}

	_, err := c.s3Client.PutObject(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to upload object %s: %w", key, err)
	}

	return nil
}

// Download retrieves a file from S3 by key.
func (c *Client) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	}

	output, err := c.s3Client.GetObject(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to download object %s: %w", key, err)
	}

	return output.Body, nil
}

// Delete removes a file from S3 by key.
func (c *Client) Delete(ctx context.Context, key string) error {
	input := &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	}

	_, err := c.s3Client.DeleteObject(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to delete object %s: %w", key, err)
	}

	return nil
}

// GenerateSignedURL generates a pre-signed URL for downloading a file.
// The expiry parameter specifies the URL validity duration.
// It is clamped to the range [5min, 60min]. If zero, the configured default is used.
func (c *Client) GenerateSignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	expiry = c.clampExpiry(expiry)

	input := &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	}

	presigned, err := c.presignClient.PresignGetObject(ctx, input,
		s3.WithPresignExpires(expiry),
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL for %s: %w", key, err)
	}

	return presigned.URL, nil
}

// HealthCheck verifies the S3 connection by listing the bucket.
func (c *Client) HealthCheck(ctx context.Context) error {
	input := &s3.HeadBucketInput{
		Bucket: aws.String(c.bucket),
	}

	_, err := c.s3Client.HeadBucket(ctx, input)
	if err != nil {
		return fmt.Errorf("s3 health check failed: %w", err)
	}

	return nil
}

// clampExpiry ensures the expiry duration is within the allowed range.
func (c *Client) clampExpiry(expiry time.Duration) time.Duration {
	if expiry <= 0 {
		return c.signedURLExpiry
	}
	if expiry < MinSignedURLExpiry {
		return MinSignedURLExpiry
	}
	if expiry > MaxSignedURLExpiry {
		return MaxSignedURLExpiry
	}
	return expiry
}
