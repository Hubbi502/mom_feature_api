package utils

import (
	"log"
	"os"
	"path/filepath"
	"time"
)

// CleanupOldFiles removes files older than specified days
func CleanupOldFiles(uploadDir string, daysOld int) error {
	threshold := time.Now().AddDate(0, 0, -daysOld)

	err := filepath.Walk(uploadDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Check if file is old enough
		if info.ModTime().Before(threshold) {
			log.Printf("Removing old file: %s (modified: %s)", path, info.ModTime().Format("2006-01-02"))
			if err := os.Remove(path); err != nil {
				log.Printf("Failed to remove %s: %v", path, err)
			}
		}

		return nil
	})

	return err
}
