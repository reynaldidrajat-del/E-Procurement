package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// LocalClient implements file storage using the local filesystem.
// Used as a fallback when S3/MinIO is not available (development mode).
type LocalClient struct {
	basePath        string
	baseURL         string
	signedURLExpiry time.Duration
}

// Compile-time check that LocalClient implements StorageBackend.
var _ StorageBackend = (*LocalClient)(nil)

// NewLocalClient creates a new local filesystem storage client.
// basePath is the root directory for file storage.
// baseURL is the HTTP base URL for serving files (e.g., "http://localhost:8080/api/v1/files").
func NewLocalClient(basePath string, baseURL string, signedURLExpiry time.Duration) (*LocalClient, error) {
	// Ensure base directory exists
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory %s: %w", basePath, err)
	}

	if signedURLExpiry <= 0 {
		signedURLExpiry = DefaultSignedURLExpiry
	}

	return &LocalClient{
		basePath:        basePath,
		baseURL:         baseURL,
		signedURLExpiry: signedURLExpiry,
	}, nil
}

// Upload saves a file to the local filesystem.
func (c *LocalClient) Upload(ctx context.Context, key string, reader io.Reader, contentType string) error {
	fullPath := filepath.Join(c.basePath, filepath.FromSlash(key))

	// Create parent directories
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Create the file
	f, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", fullPath, err)
	}
	defer f.Close()

	// Write content
	if _, err := io.Copy(f, reader); err != nil {
		return fmt.Errorf("failed to write file %s: %w", fullPath, err)
	}

	return nil
}

// Download retrieves a file from the local filesystem.
func (c *LocalClient) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	fullPath := filepath.Join(c.basePath, filepath.FromSlash(key))

	f, err := os.Open(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", key)
		}
		return nil, fmt.Errorf("failed to open file %s: %w", fullPath, err)
	}

	return f, nil
}

// Delete removes a file from the local filesystem.
func (c *LocalClient) Delete(ctx context.Context, key string) error {
	fullPath := filepath.Join(c.basePath, filepath.FromSlash(key))

	if err := os.Remove(fullPath); err != nil {
		if os.IsNotExist(err) {
			return nil // Already deleted
		}
		return fmt.Errorf("failed to delete file %s: %w", fullPath, err)
	}

	return nil
}

// GenerateSignedURL returns a direct download URL for local files.
// In local mode, this just returns the file path as a URL parameter.
func (c *LocalClient) GenerateSignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	// For local storage, return a URL that the backend can serve directly
	encodedKey := url.PathEscape(key)
	downloadURL := fmt.Sprintf("%s/local/%s", c.baseURL, encodedKey)
	return downloadURL, nil
}

// HealthCheck verifies the local storage directory exists and is writable.
func (c *LocalClient) HealthCheck(ctx context.Context) error {
	// Check if base directory exists
	info, err := os.Stat(c.basePath)
	if err != nil {
		return fmt.Errorf("local storage health check failed: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("local storage path is not a directory: %s", c.basePath)
	}

	// Test write permissions
	testFile := filepath.Join(c.basePath, ".healthcheck")
	f, err := os.Create(testFile)
	if err != nil {
		return fmt.Errorf("local storage is not writable: %w", err)
	}
	f.Close()
	os.Remove(testFile)

	return nil
}
