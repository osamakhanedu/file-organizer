package main

import (
	"os"
	"path/filepath"
)

var fileTypes = map[string]string{
	".txt":  "Text File",
	".jpg":  "Image File",
	".png":  "Image File",
	".pdf":  "PDF Document",
	".docx": "Word Document",
	".mp3":  "Audio File",
	".mp4":  "Video File",
	".go":   "Go Source File",
}

// organizeFiles organizes files in the specified directory.

func organizeFiles(dirPath string) error {

	entries, err := os.ReadDir(dirPath)

	if err != nil {
		return err
	}

	for _, entry := range entries {

		if entry.IsDir() {
			continue
		}

		extension := filepath.Ext(entry.Name())

		if folderName, exists := fileTypes[extension]; exists {

			targetDir := filepath.Join(dirPath, folderName)

			if err := os.MkdirAll(targetDir, 0755); err != nil {
				return err
			}
		}

	}

}
