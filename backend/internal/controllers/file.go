package controllers

import (
	"backend/internal/services"
	"backend/internal/utils"
	"math"
	"mime/multipart"
	"pkg/infra"
	filemodel "pkg/models/file"
	statmodel "pkg/models/stat"
	s "pkg/services"
	u "pkg/utils"
	"time"

	"github.com/labstack/echo/v5"
)

func CreateUploadTask(c *echo.Context) error {
	// cc := c.(*middleware.CustomContext)
	r := new(filemodel.FileInfo)
	if err := c.Bind(r); err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	if r.FileSize == 0 || r.MimeType == "" || r.FileHash == "" {
		return utils.HTTPErrorHandler(c, ErrInvalidRequest)
	}
	fileId, err := u.GetFileId(r.FileHash, r.FileSize)
	if err != nil {
		return utils.HTTPErrorHandler(c, ErrInvalidRequest)
	}
	fileInfo, err := filemodel.GetRedisFileInfo(fileId)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	if fileInfo != nil {
		root, err := infra.GetUploadDir()
		if err != nil {
			return utils.HTTPErrorHandler(c, err)
		}
		defer root.Close() //nolint:errcheck
		sliceList, err := s.GetFileSliceList(fileId, root)
		if err != nil {
			return utils.HTTPErrorHandler(c, err)
		}
		return utils.HTTPSuccessHandler(c, map[string]any{
			"size":       fileInfo.FileSize,
			"mime_type":  fileInfo.MimeType,
			"hash":       fileInfo.FileHash,
			"type":       fileInfo.FileType,
			"expire":     fileInfo.Expire,
			"id":         fileId,
			"chunk_size": fileInfo.ChunkSize,
			"chunks":     sliceList,
		})
	}
	maxStorageSize, err := u.GetFileSize(infra.GetConfig().Upload.Maximum)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	fileInfoMap, err := filemodel.GetRedisFileInfoAll()
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	totalSize := int64(0)
	for _, value := range fileInfoMap {
		fileInfo, err := filemodel.JsonFileInfoToDomain(value)
		if err != nil {
			return utils.HTTPErrorHandler(c, err)
		}
		totalSize += fileInfo.FileSize
	}
	if totalSize+r.FileSize > int64(maxStorageSize) {
		return utils.HTTPErrorHandler(c, ErrInsufficientStorage)
	}

	ChunkSize := int64(0.25 * 1024 * 1024)
	// 根据文件大小动态调整块大小
	for r.FileSize/ChunkSize > 1000 {
		ChunkSize *= 2
	}
	redisFileInfo, err := filemodel.SetRedisFileInfo(fileId, func(fileInfo *filemodel.RedisFileInfo) *filemodel.RedisFileInfo {
		fileInfo.FileType = filemodel.FileTypeInit
		fileInfo.FileInfo = filemodel.FileInfo{
			FileSize:  r.FileSize,
			MimeType:  r.MimeType,
			FileHash:  r.FileHash,
			ChunkSize: ChunkSize,
		}
		return fileInfo
	})
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	err = s.SetUploadRemoveTask(fileId, time.Duration(redisFileInfo.Expire)*time.Second)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	return utils.HTTPSuccessHandler(c, map[string]any{
		"size":       redisFileInfo.FileSize,
		"mime_type":  redisFileInfo.MimeType,
		"hash":       redisFileInfo.FileHash,
		"type":       redisFileInfo.FileType,
		"expire":     redisFileInfo.Expire,
		"id":         fileId,
		"chunk_size": redisFileInfo.ChunkSize,
	})
}

type UploadFileSliceProps struct {
	FileId    string                `form:"id"`
	FileIndex int64                 `form:"index"`
	FileSlice *multipart.FileHeader `form:"file"`
}

func UploadFileSlice(c *echo.Context) error {
	r := new(UploadFileSliceProps)
	if err := c.Bind(r); err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	if r.FileId == "" || r.FileIndex == 0 || r.FileSlice == nil || !u.VaildFileId(r.FileId) {
		return utils.HTTPErrorHandler(c, ErrInvalidRequest)
	}
	fileInfo, err := filemodel.GetRedisFileInfo(r.FileId)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	if fileInfo == nil {
		return utils.HTTPErrorHandler(c, ErrFileInfoNotFound)
	}

	now := time.Now().Unix()
	if fileInfo.CreatedAt+fileInfo.Expire < now {
		return utils.HTTPErrorHandler(c, ErrUploadTaskExpired)
	}

	if fileInfo.FileType != filemodel.FileTypeInit {
		return utils.HTTPErrorHandler(c, ErrInvalidUploadTaskState)
	}
	if r.FileIndex > ((fileInfo.FileSize / fileInfo.ChunkSize) + 1) {
		return utils.HTTPErrorHandler(c, ErrInvalidFileSliceIndex)
	}

	if r.FileSlice.Size > fileInfo.ChunkSize {
		return utils.HTTPErrorHandler(c, ErrInvalidFileSliceSize)
	}

	// 打开文件
	file, err := r.FileSlice.Open()
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	defer file.Close() //nolint:errcheck

	root, err := infra.GetUploadDir()
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	defer root.Close() //nolint:errcheck

	if _, err := services.CreateFileSlice(r.FileId, root, file, r.FileIndex); err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	return utils.HTTPSuccessHandler(c, map[string]any{
		"message": "成功上传",
	})
}

type FinishUploadTaskProps struct {
	FileId string `json:"id"`
}

func FinishUploadTask(c *echo.Context) error {
	r := new(FinishUploadTaskProps)
	if err := c.Bind(r); err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	if r.FileId == "" || !u.VaildFileId(r.FileId) {
		return utils.HTTPErrorHandler(c, ErrInvalidRequest)
	}

	fileInfo, err := filemodel.GetRedisFileInfo(r.FileId)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	if fileInfo == nil {
		return utils.HTTPErrorHandler(c, ErrFileInfoNotFound)
	}

	if fileInfo.FileType != filemodel.FileTypeInit {
		return utils.HTTPErrorHandler(c, ErrInvalidUploadTaskState)
	}

	now := time.Now().Unix()
	if fileInfo.CreatedAt+fileInfo.Expire < now {
		return utils.HTTPErrorHandler(c, ErrUploadTaskExpired)
	}

	root, err := infra.GetUploadDir()
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	defer root.Close() //nolint:errcheck

	fileSliceList, err := s.GetFileSliceList(r.FileId, root)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	if len(fileSliceList) != int(math.Ceil(float64(fileInfo.FileSize)/float64(fileInfo.ChunkSize))) {
		return utils.HTTPErrorHandler(c, ErrIncompleteFileSlices)
	}

	if err = services.MergeFileSlices(r.FileId, root, fileSliceList); err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	// 计算文件SHA1
	file, err := root.Open(r.FileId)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	defer file.Close() //nolint:errcheck

	file_hash, err := u.GetFileSHA1(file)
	if err != nil || file_hash != fileInfo.FileHash {
		defer root.Remove(r.FileId) //nolint:errcheck
		if err == nil {
			return utils.HTTPErrorHandler(c, ErrFileHashMismatch)
		}
		return utils.HTTPErrorHandler(c, err)
	}

	// 更新文件信息
	fileInfo, err = filemodel.SetRedisFileInfo(r.FileId, func(fileInfo *filemodel.RedisFileInfo) *filemodel.RedisFileInfo {
		fileInfo.FileType = filemodel.FileTypeUpload
		return fileInfo
	})
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	// 统计
	statData, err := statmodel.DomainFileStatDataToJson(&statmodel.FileStatData{
		FileSize: fileInfo.FileSize,
		FileID:   r.FileId,
	})
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}
	err = statmodel.AppendRedisStat(statmodel.FileZSetKey, time.Now().Unix(), statData)
	if err != nil {
		return utils.HTTPErrorHandler(c, err)
	}

	return utils.HTTPSuccessHandler(c, map[string]any{
		"size":      fileInfo.FileSize,
		"mime_type": fileInfo.MimeType,
		"hash":      fileInfo.FileHash,
		"type":      filemodel.FileTypeUpload,
		"id":        r.FileId,
	})
}
