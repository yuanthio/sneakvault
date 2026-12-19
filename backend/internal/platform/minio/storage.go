package minio

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

// ObjectStorage is the S3-compatible storage contract for product images.
type ObjectStorage interface {
	EnsureBucket(ctx context.Context) error
	PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) (string, error)
	RemoveObject(ctx context.Context, objectKey string) error
	PresignedGetURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error)
	PublicURL(objectKey string) string
	HealthCheck(ctx context.Context) error
}

// Client talks to Silo (or any MinIO-compatible endpoint) through minio-go.
type Client struct {
	mc             *miniogo.Client
	bucket         string
	publicEndpoint string
}

// New constructs an ObjectStorage client and ensures the product bucket exists.
func New(ctx context.Context, cfg config.MinIOConfig) (*Client, error) {
	endpoint := strings.TrimPrefix(strings.TrimPrefix(cfg.Endpoint, "https://"), "http://")

	mc, err := miniogo.New(endpoint, &miniogo.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client: %w", err)
	}

	client := &Client{
		mc:             mc,
		bucket:         cfg.Bucket,
		publicEndpoint: strings.TrimRight(cfg.PublicEndpoint, "/"),
	}

	ensureCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := client.EnsureBucket(ensureCtx); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *Client) EnsureBucket(ctx context.Context) error {
	exists, err := c.mc.BucketExists(ctx, c.bucket)
	if err != nil {
		return fmt.Errorf("check bucket: %w", err)
	}
	if !exists {
		if err := c.mc.MakeBucket(ctx, c.bucket, miniogo.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("create bucket %q: %w", c.bucket, err)
		}
	}
	// Public read so catalog <img>/next/image can load product photos from Silo.
	if err := c.ensurePublicRead(ctx); err != nil {
		return err
	}
	return nil
}

func (c *Client) ensurePublicRead(ctx context.Context) error {
	policy := fmt.Sprintf(`{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": ["*"]},
    "Action": ["s3:GetObject"],
    "Resource": ["arn:aws:s3:::%s/*"]
  }]
}`, c.bucket)
	if err := c.mc.SetBucketPolicy(ctx, c.bucket, policy); err != nil {
		return fmt.Errorf("set bucket policy: %w", err)
	}
	return nil
}

func (c *Client) PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) (string, error) {
	objectKey = strings.TrimPrefix(objectKey, "/")
	_, err := c.mc.PutObject(ctx, c.bucket, objectKey, reader, size, miniogo.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("put object: %w", err)
	}
	return c.PublicURL(objectKey), nil
}

func (c *Client) RemoveObject(ctx context.Context, objectKey string) error {
	objectKey = strings.TrimPrefix(objectKey, "/")
	if err := c.mc.RemoveObject(ctx, c.bucket, objectKey, miniogo.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("remove object: %w", err)
	}
	return nil
}

func (c *Client) PresignedGetURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error) {
	objectKey = strings.TrimPrefix(objectKey, "/")
	u, err := c.mc.PresignedGetObject(ctx, c.bucket, objectKey, expiry, url.Values{})
	if err != nil {
		return "", fmt.Errorf("presign get: %w", err)
	}
	return u.String(), nil
}

func (c *Client) PublicURL(objectKey string) string {
	objectKey = strings.TrimPrefix(objectKey, "/")
	return fmt.Sprintf("%s/%s/%s", c.publicEndpoint, c.bucket, objectKey)
}

func (c *Client) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := c.mc.BucketExists(ctx, c.bucket)
	return err
}
