package storage

import (
	"context"
	"io"
	"time"
)

// Disk defines the contract for storage drivers (Local, S3, etc.)
type Disk interface {
	// Put writes byte contents to a file.
	Put(ctx context.Context, path string, contents []byte) error

	// PutReader streams data from an io.Reader to a file (ideal for large uploads).
	PutReader(ctx context.Context, path string, reader io.Reader) error

	// Get reads the entire file into memory.
	Get(ctx context.Context, path string) ([]byte, error)

	// GetReader returns a stream to read the file (ideal for large downloads).
	GetReader(ctx context.Context, path string) (io.ReadCloser, error)

	// Delete removes a file.
	Delete(ctx context.Context, path string) error

	// Exists checks if a file exists.
	Exists(ctx context.Context, path string) (bool, error)

	// URL returns the public URL for the given path.
	URL(path string) string

	// TemporaryURL generates a time-limited pre-signed URL (S3 only, returns error on Local).
	TemporaryURL(ctx context.Context, path string, expiration time.Duration) (string, error)

	Mkdir(ctx context.Context, path string) error
	DeleteDir(ctx context.Context, path string) error
}

// Manager holds the active disk and provides a clean API.
type Manager struct {
	disk Disk
}

// NewManager creates a new Storage Manager with the specified Disk.
func NewManager(disk Disk) *Manager {
	return &Manager{disk: disk}
}

// Disk returns the underlying driver (useful if you need driver-specific type assertions).
func (m *Manager) Disk() Disk {
	return m.disk
}

// --- Proxy Methods for convenience ---

func (m *Manager) Put(ctx context.Context, path string, contents []byte) error {
	return m.disk.Put(ctx, path, contents)
}

func (m *Manager) PutReader(ctx context.Context, path string, reader io.Reader) error {
	return m.disk.PutReader(ctx, path, reader)
}

func (m *Manager) Get(ctx context.Context, path string) ([]byte, error) {
	return m.disk.Get(ctx, path)
}

func (m *Manager) Delete(ctx context.Context, path string) error {
	return m.disk.Delete(ctx, path)
}

func (m *Manager) Exists(ctx context.Context, path string) (bool, error) {
	return m.disk.Exists(ctx, path)
}

func (m *Manager) URL(path string) string {
	return m.disk.URL(path)
}

func (m *Manager) Mkdir(ctx context.Context, path string) error {
	return m.disk.Mkdir(ctx, path)
}

func (m *Manager) DeleteDir(ctx context.Context, path string) error {
	return m.disk.DeleteDir(ctx, path)
}
