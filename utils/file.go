package utils

import (
	"os"
	"path/filepath"
	"strings"
)

func GetNewFiles(watchDir string, processedFiles []string) ([]string, error) {
	var newFiles []string

	files, err := os.ReadDir(watchDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".tsv") {
			if !contains(processedFiles, file.Name()) {
				newFiles = append(newFiles, filepath.Join(watchDir, file.Name()))
			}
		}
	}

	return newFiles, nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
