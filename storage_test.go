package storage

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

// setupTestManager creates a Manager with a LocalDisk pointing to a temporary directory.
// This ensures tests are isolated, fast, and leave no files behind.
func setupTestManager(t *testing.T) *Manager {
	t.Helper()
	tempDir := t.TempDir()
	disk, err := NewLocalDisk(tempDir, "http://localhost/storage")
	if err != nil {
		t.Fatalf("failed to create local disk: %v", err)
	}
	return NewManager(disk)
}

// TestPutAndGet tests uploading and downloading raw byte slices.
func TestPutAndGet(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()
	path := "test.txt"
	content := []byte("hello world")

	err := m.Put(ctx, path, content)
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	got, err := m.Get(ctx, path)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(got, content) {
		t.Errorf("expected %q, got %q", content, got)
	}
}

// TestPutReaderAndGetReader tests streaming large files (simulated via strings.NewReader).
func TestPutReaderAndGetReader(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()
	path := "large_stream.txt"

	// Simulate a massive file stream (e.g., an HTTP multipart upload)
	content := strings.Repeat("this is a simulated large file stream\n", 1000)
	reader := strings.NewReader(content)

	err := m.PutReader(ctx, path, reader)
	if err != nil {
		t.Fatalf("PutReader failed: %v", err)
	}

	// Access GetReader via the underlying Disk interface
	rc, err := m.Disk().GetReader(ctx, path)
	if err != nil {
		t.Fatalf("GetReader failed: %v", err)
	}
	defer rc.Close()

	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}

	if string(got) != content {
		t.Errorf("streamed content mismatch. Expected length %d, got %d", len(content), len(got))
	}
}

// TestExistsAndDelete tests file existence checking and deletion.
func TestExistsAndDelete(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()
	path := "delete_me.txt"

	// 1. Should not exist initially
	exists, err := m.Exists(ctx, path)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if exists {
		t.Error("expected file to not exist initially")
	}

	// 2. Create it
	err = m.Put(ctx, path, []byte("data"))
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// 3. Should exist now
	exists, err = m.Exists(ctx, path)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Error("expected file to exist after Put")
	}

	// 4. Delete it
	err = m.Delete(ctx, path)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// 5. Should not exist anymore
	exists, err = m.Exists(ctx, path)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if exists {
		t.Error("expected file to not exist after Delete")
	}
}

// TestNestedDirectoryCreation ensures Put automatically creates subdirectories.
func TestNestedDirectoryCreation(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()
	path := "deeply/nested/folder/file.txt"
	content := []byte("nested content")

	err := m.Put(ctx, path, content)
	if err != nil {
		t.Fatalf("Put failed to create nested directories: %v", err)
	}

	got, err := m.Get(ctx, path)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if !bytes.Equal(got, content) {
		t.Errorf("expected %q, got %q", content, got)
	}
}

// TestURL tests the public URL generation.
func TestURL(t *testing.T) {
	m := setupTestManager(t)
	path := "images/photo.jpg"
	expected := "http://localhost/storage/images/photo.jpg"

	got := m.URL(path)
	if got != expected {
		t.Errorf("expected URL %q, got %q", expected, got)
	}
}

// TestPathTraversalSecurity is a CRITICAL security test.
// It ensures malicious users cannot use "../" to read or write outside the storage root.
func TestPathTraversalSecurity(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()
	maliciousPath := "../../../etc/passwd"

	// 1. Attempt to write outside the root directory
	err := m.Put(ctx, maliciousPath, []byte("malicious"))
	if err == nil {
		t.Fatal("SECURITY FLAW: expected error for path traversal on Put, got nil")
	}

	// 2. Attempt to read outside the root directory
	_, err = m.Get(ctx, maliciousPath)
	if err == nil {
		t.Fatal("SECURITY FLAW: expected error for path traversal on Get, got nil")
	}

	// 3. Attempt to check existence outside
	_, err = m.Exists(ctx, maliciousPath)
	if err == nil {
		t.Fatal("SECURITY FLAW: expected error for path traversal on Exists, got nil")
	}

	// 4. Attempt with absolute path
	_, err = m.Get(ctx, "/etc/passwd")
	if err == nil {
		t.Fatal("SECURITY FLAW: expected error for absolute path on Get, got nil")
	}
}

func TestMkdirAndDeleteDir(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()
	dirPath := "uploads/invoices/2026"

	// 1. Create nested directories
	err := m.Mkdir(ctx, dirPath)
	if err != nil {
		t.Fatalf("Mkdir failed: %v", err)
	}

	// 2. Verify it exists by checking if we can write a file inside it
	testFile := dirPath + "/test.txt"
	err = m.Put(ctx, testFile, []byte("hello"))
	if err != nil {
		t.Fatalf("Put inside created directory failed: %v", err)
	}

	// 3. Delete the entire directory tree
	err = m.DeleteDir(ctx, "uploads")
	if err != nil {
		t.Fatalf("DeleteDir failed: %v", err)
	}

	// 4. Verify the file inside is gone
	exists, _ := m.Exists(ctx, testFile)
	if exists {
		t.Error("expected file to be deleted when parent directory was removed")
	}
}

func TestMkdir_PathTraversalSecurity(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()

	// Attempt to create a directory outside the root
	err := m.Mkdir(ctx, "../../../etc/malicious")
	if err == nil {
		t.Fatal("SECURITY FLAW: expected error for path traversal on Mkdir, got nil")
	}
}

func TestDeleteDir_NonExistent(t *testing.T) {
	m := setupTestManager(t)
	ctx := context.Background()

	// Should not error if directory doesn't exist (Laravel-style behavior)
	err := m.DeleteDir(ctx, "nonexistent/folder")
	if err != nil {
		t.Errorf("expected no error for non-existent directory, got: %v", err)
	}
}
