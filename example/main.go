package main

import (
	"context"
	"fmt"
	"log"
	_ "os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/mwangaben/storage" // Replace with your module path
)

func main() {
	_ = godotenv.Load()

	// 1. Initialize Storage from .env
	store, err := storage.NewManagerFromEnv()
	if err != nil {
		log.Fatalf("Storage init failed: %v", err)
	}

	ctx := context.Background()
	filePath := "invoices/2026/receipt.txt"

	// 2. Write a file (Put)
	err = store.Put(ctx, filePath, []byte("Hello, this is your receipt!"))
	if err != nil {
		log.Fatalf("Put failed: %v", err)
	}
	fmt.Println("✅ File written successfully!")

	// 3. Check if it exists
	exists, _ := store.Exists(ctx, filePath)
	fmt.Printf("File exists: %v\n", exists)

	// 4. Read the file (Get)
	contents, err := store.Get(ctx, filePath)
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}
	fmt.Printf("File contents: %s\n", string(contents))

	// 5. Get the Public URL
	fmt.Printf("Public URL: %s\n", store.URL(filePath))

	// 6. Streaming large files (PutReader / GetReader)
	// Imagine this is an HTTP request body or a massive 5GB database backup
	largeDataReader := strings.NewReader("This is a massive stream of data...")
	err = store.PutReader(ctx, "backups/huge-dump.sql", largeDataReader)
	if err != nil {
		log.Fatalf("PutReader failed: %v", err)
	}
	fmt.Println("✅ Large file streamed successfully!")

	// 7. Generate a Pre-Signed Temporary URL (S3 Only)
	// If using S3, this generates a secure URL that expires in 15 minutes.
	// If using Local, it will safely return an error.
	tempURL, err := store.Disk().TemporaryURL(ctx, filePath, 15*time.Minute)
	if err != nil {
		fmt.Printf("Temporary URL info: %v\n", err)
	} else {
		fmt.Printf("Temporary URL: %s\n", tempURL)
	}

	// 8. Delete the file
	err = store.Delete(ctx, filePath)
	if err != nil {
		log.Fatalf("Delete failed: %v", err)
	}
	fmt.Println("🗑️ File deleted.")
}
