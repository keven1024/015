package infra

import (
	"os"
	"path/filepath"
)

func GetUploadDirPath() (string, error) {
	uploadPath := GetConfig().Upload.Path
	if uploadPath == "" {
		basepath, err := os.Getwd()
		if err != nil {
			return "", err
		}
		uploadPath = filepath.Join(basepath, "uploads")
	}
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		return "", err
	}
	return uploadPath, nil
}

func GetUploadDir() (*os.Root, error) {
	path, err := GetUploadDirPath()
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(path)
}
