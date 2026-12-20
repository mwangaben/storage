package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type LocalDisk struct {
	root    string
	baseURL string
}

// NewLocalDisk creates a local filesystem driver.
// root: The absolute or relative base directory (e.g., "./storage/app").
// baseURL: The public URL prefix (e.g., "http://localhost:8080/storage").
func NewLocalDisk(root string, baseURL string) (*LocalDisk, error) {
	// Ensure the root directory exists
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("invalid root path: %w", err)
	}

	if err := os.MkdirAll(absRoot, 0755); err != nil {
		return nil, fmt.Errorf("failed to create root directory: %w", err)
	}

	return &LocalDisk{
		root:    absRoot,
		baseURL: strings.TrimRight(baseURL, "/"),
	}, nil
}

// safePath resolves the path and ensures it doesn't escape the root directory.
func (d *LocalDisk) safePath(path string) (string, error) {
	// Clean the path to resolve any "../" or "./"
	cleanPath := filepath.Clean(path)

	// Prevent absolute paths and explicit traversal
	if filepath.IsAbs(cleanPath) || strings.HasPrefix(cleanPath, "..") {
		return "", fmt.Errorf("invalid path: %s", path)
	}

	fullPath := filepath.Join(d.root, cleanPath)

	// Final security check: ensure the resolved path is still inside the root
	if !strings.HasPrefix(fullPath, d.root) {
		return "", fmt.Errorf("path traversal detected: %s", path)
	}

	return fullPath, nil
}

func (d *LocalDisk) Put(ctx context.Context, path string, contents []byte) error {
	fullPath, err := d.safePath(path)
	if err != nil {
		return err
	}

	// Automatically create subdirectories
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(fullPath, contents, 0644)
}

func (d *LocalDisk) PutReader(ctx context.Context, path string, reader io.Reader) error {
	fullPath, err := d.safePath(path)
	if err != nil {
		return err
	}

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.Create(fullPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, reader)
	return err
}

func (d *LocalDisk) Get(ctx context.Context, path string) ([]byte, error) {
	fullPath, err := d.safePath(path)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(fullPath)
}

func (d *LocalDisk) GetReader(ctx context.Context, path string) (io.ReadCloser, error) {
	fullPath, err := d.safePath(path)
	if err != nil {
		return nil, err
	}
	return os.Open(fullPath)
}

func (d *LocalDisk) Delete(ctx context.Context, path string) error {
	fullPath, err := d.safePath(path)
	if err != nil {
		return err
	}
	err = os.Remove(fullPath)
	if os.IsNotExist(err) {
		return nil // Laravel's Storage::delete() doesn't fail if file is missing
	}
	return err
}

func (d *LocalDisk) Exists(ctx context.Context, path string) (bool, error) {
	fullPath, err := d.safePath(path)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(fullPath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (d *LocalDisk) URL(path string) string {
	return fmt.Sprintf("%s/%s", d.baseURL, strings.TrimLeft(path, "/"))
}

func (d *LocalDisk) TemporaryURL(ctx context.Context, path string, expiration time.Duration) (string, error) {
	return "", fmt.Errorf("temporary URLs are not supported on the local disk")
}

// Add these methods to the LocalDisk struct in driver_local.go

func (d *LocalDisk) Mkdir(ctx context.Context, path string) error {
	fullPath, err := d.safePath(path)
	if err != nil {
		return err
	}
	return os.MkdirAll(fullPath, 0755)
}

func (d *LocalDisk) DeleteDir(ctx context.Context, path string) error {
	fullPath, err := d.safePath(path)
	if err != nil {
		return err
	}

	// Check if directory exists first to avoid errors
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Laravel-style: don't error if it doesn't exist
		}
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("path is not a directory: %s", path)
	}

	return os.RemoveAll(fullPath) // Removes the directory and all its contents
}
