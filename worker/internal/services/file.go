package services

import (
	"os"
	filemodel "pkg/models/file"
	"pkg/services"
	u "pkg/utils"
	"time"
)

type GenStandardFileReturn struct {
	FileId string
	filemodel.FileInfo
}

// 生成标准格式的file
func GenStandardFile(root *os.Root, filePath string, mimeType string) (GenStandardFileReturn, error) {
	if _, err := root.Stat(filePath); os.IsNotExist(err) {
		return GenStandardFileReturn{}, ErrFileNotFound
	}
	file, err := root.Open(filePath)
	if err != nil {
		return GenStandardFileReturn{}, err
	}
	defer file.Close() //nolint:errcheck

	fileInfo, err := file.Stat()
	if err != nil {
		return GenStandardFileReturn{}, err
	}
	fileSize := fileInfo.Size()

	fileHash, err := u.GetFileSHA1(file)
	if err != nil {
		return GenStandardFileReturn{}, err
	}

	fileId, err := u.GetFileId(fileHash, fileSize)
	if err != nil {
		return GenStandardFileReturn{}, err
	}

	if err := root.Rename(filePath, fileId); err != nil {
		return GenStandardFileReturn{}, err
	}
	redisFileInfo, err := filemodel.SetRedisFileInfo(fileId, func(fileInfo *filemodel.RedisFileInfo) *filemodel.RedisFileInfo {
		fileInfo.FileInfo = filemodel.FileInfo{
			FileSize: fileSize,
			FileHash: fileHash,
			MimeType: mimeType,
		}
		fileInfo.FileType = filemodel.FileTypeUpload
		return fileInfo
	})
	if err != nil {
		return GenStandardFileReturn{}, err
	}
	err = services.SetFileRemoveTask(fileId, time.Duration(redisFileInfo.Expire)*time.Second)
	if err != nil {
		return GenStandardFileReturn{}, err
	}
	return GenStandardFileReturn{
		FileId: fileId,
		FileInfo: filemodel.FileInfo{
			FileSize: fileSize,
			FileHash: fileHash,
			MimeType: mimeType,
		},
	}, nil
}
