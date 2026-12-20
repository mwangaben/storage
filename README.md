# 📁 Go Storage

A lightweight, secure, and driver-agnostic file storage package for Go, heavily inspired by Laravel's `Storage` facade.

Instead of writing custom file I/O logic or wrestling with AWS SDK boilerplate, `storage` provides a clean, unified API to read, write, stream, and manage files across **Local Disks** and **S3-compatible Object Stores** (AWS S3, MinIO, Cloudflare R2, DigitalOcean Spaces).

## ✨ Features

- **Unified API:** Switch between Local and S3 storage simply by changing an environment variable.
- **Secure by Default:** The Local driver includes built-in path traversal protection to prevent malicious `../../etc/passwd` attacks.
- **Stream Support:** `PutReader` and `GetReader` allow you to stream massive files (like video uploads or database backups) directly to disk/S3 without loading them into RAM.
- **Pre-Signed URLs:** Generate secure, time-limited temporary URLs for private S3 files.
- **Directory Management:** Easily create folders (or S3 prefixes) via `MakeDirectory`.
- **Environment-Aware:** Automatically configures the correct driver based on your `.env` file.

## 📦 Installation

```bash
go get github.com/mwangaben/storage
go get github.com/joho/godotenv # For .env configuration
```

*Note: If using the S3 driver, you will also need the AWS SDK v2 packages:*
```bash
go get github.com/aws/aws-sdk-go-v2@v1.30.3
go get github.com/aws/aws-sdk-go-v2/config@v1.27.27
go get github.com/aws/aws-sdk-go-v2/service/s3@v1.58.3
```

## 🚀 Quick Start

### 1. Define your `.env` file
```env
# Supported: "local", "s3"
STORAGE_DISK=local

# Local Disk Config
STORAGE_LOCAL_ROOT=./storage/app
STORAGE_LOCAL_URL=http://localhost:8080/storage

# S3 Config (Used if STORAGE_DISK=s3)
AWS_REGION=us-east-1
AWS_BUCKET=my-app-bucket
AWS_ACCESS_KEY_ID=your-access-key
AWS_SECRET_ACCESS_KEY=your-secret-key
# Optional: Use AWS_ENDPOINT for MinIO, R2, or Spaces
AWS_ENDPOINT= 
```

### 2. Use the Storage Manager
```go
package main

import (
    "context"
    "log"
    "os"
    "time"

    "github.com/joho/godotenv"
    "github.com/mwangaben/storage"
)

func main() {
    _ = godotenv.Load()

    // Initialize Storage from .env
    store, err := storage.NewManagerFromEnv()
    if err != nil {
        log.Fatalf("Storage init failed: %v", err)
    }

    ctx := context.Background()
    filePath := "invoices/2026/receipt.txt"

    // Write a file
    err = store.Put(ctx, filePath, []byte("Hello, this is your receipt!"))
    if err != nil {
        log.Fatalf("Put failed: %v", err)
    }

    // Read a file
    contents, _ := store.Get(ctx, filePath)
    log.Printf("File contents: %s\n", string(contents))

    // Get the Public URL
    log.Printf("Public URL: %s\n", store.URL(filePath))

    // Generate a Pre-Signed Temporary URL (S3 Only, valid for 15 mins)
    tempURL, err := store.Disk().TemporaryURL(ctx, filePath, 15*time.Minute)
    if err == nil {
        log.Printf("Temporary URL: %s\n", tempURL)
    }

    // Delete the file
    store.Delete(ctx, filePath)
}
```

## 🧰 API Reference

The `Manager` struct proxies all methods to the underlying `Disk` interface. Every method accepts a `context.Context` to allow for timeouts and graceful cancellations.

| Method | Description |
| :--- | :--- |
| `Put(ctx, path, []byte)` | Writes byte contents to a file. Automatically creates subdirectories. |
| `PutReader(ctx, path, io.Reader)` | Streams data from an `io.Reader` to a file (ideal for large HTTP uploads). |
| `Get(ctx, path)` | Reads the entire file into memory as a byte slice. |
| `GetReader(ctx, path)` | Returns an `io.ReadCloser` stream to read the file (ideal for large downloads). |
| `Delete(ctx, path)` | Removes a file. Does not error if the file is already missing. |
| `Exists(ctx, path)` | Checks if a file exists. Returns `(bool, error)`. |
| `MakeDirectory(ctx, path)` | Creates a directory locally, or a 0-byte prefix object in S3. |
| `URL(path)` | Returns the public URL for the given path based on the configured Base URL. |

### S3-Specific Methods
To access S3-specific features, type-assert or call via the underlying `Disk()` interface:

```go
// Generate a pre-signed URL that expires in 1 hour
url, err := store.Disk().TemporaryURL(ctx, "private-docs/contract.pdf", 1*time.Hour)
```
*(Note: Calling `TemporaryURL` on the Local driver will safely return an error).*

## 🛡️ Security: Path Traversal Protection

When using the `local` driver, the package automatically sanitizes all paths. If a malicious user attempts to upload or read a file named `../../../etc/passwd` via an HTTP form, the `LocalDisk` driver will instantly reject it with an error, keeping your server secure.

```go
// This will return an error: "path traversal detected"
store.Put(ctx, "../../../etc/passwd", []byte("malicious"))
```

## ⚙️ Environment Configuration

Create a `.env` file in the root of your project to control the behavior of the storage system without changing a single line of Go code.

### Local Development
```env
STORAGE_DISK=local
STORAGE_LOCAL_ROOT=./storage/app
STORAGE_LOCAL_URL=http://localhost:8080/storage
```

### Production (AWS S3)
```env
STORAGE_DISK=s3
AWS_REGION=us-east-1
AWS_BUCKET=my-production-bucket
AWS_ACCESS_KEY_ID=AKIA...
AWS_SECRET_ACCESS_KEY=...
AWS_URL=https://cdn.myapp.com # Optional: Custom CDN URL for public files
```

### S3-Compatible (Cloudflare R2, MinIO, DigitalOcean Spaces)
```env
STORAGE_DISK=s3
AWS_REGION=auto
AWS_BUCKET=my-r2-bucket
AWS_ACCESS_KEY_ID=...
AWS_SECRET_ACCESS_KEY=...
AWS_ENDPOINT=https://<account-id>.r2.cloudflarestorage.com
```

## 🧪 Testing

Because the package relies on the `Disk` interface, testing your file logic is trivial. You don't need AWS credentials or a real file system in your CI pipeline; just use Go's built-in `t.TempDir()`.

```go
func TestFileUpload(t *testing.T) {
    // Create an isolated, temporary directory for the test
    tempDir := t.TempDir()
    disk, _ := storage.NewLocalDisk(tempDir, "http://localhost")
    store := storage.NewManager(disk)

    ctx := context.Background()
    
    // Push a file
    err := store.Put(ctx, "test.txt", []byte("hello"))
    if err != nil {
        t.Fatal(err)
    }

    // Verify it exists
    exists, _ := store.Exists(ctx, "test.txt")
    if !exists {
        t.Fatal("expected file to exist")
    }
}
```

## 📄 License

MIT License. Feel free to use, modify, and distribute in your personal and commercial projects.