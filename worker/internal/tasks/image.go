package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	filemodel "pkg/models/file"
	taskmodel "pkg/models/task"
	u "pkg/utils"
	"worker/internal/services"

	"github.com/hibiken/asynq"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/samber/lo"
	"go.uber.org/zap"
)

type imageProcessFile struct {
	original *imageProcessFileInfo
	current  imageProcessFileInfo
}

type imageProcessFileInfo struct {
	ID       string `json:"id"`
	FileSize int64  `json:"size"`
	MimeType string `json:"mime_type"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

func ProcessImage(_ context.Context, task *asynq.Task) error {
	var payload ImageProcessTaskPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return err
	}
	if len(payload.FileIds) == 0 {
		return fmt.Errorf("%w: file_ids must not be empty", ErrInvalidImageConfig)
	}

	preArgs, err := getMagickPreProgressArgs(payload.Config)
	if err != nil {
		return err
	}
	root, err := u.GetUploadDir()
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck

	imageProcessFileList := lo.FilterMap(payload.FileIds, func(id string, _ int) (imageProcessFile, bool) {
		if !u.VaildFileId(id) {
			return imageProcessFile{}, false
		}
		fileInfo, err := filemodel.GetRedisFileInfo(id)
		if err != nil {
			return imageProcessFile{}, false
		}
		if fileInfo == nil || fileInfo.FileType != filemodel.FileTypeUpload {
			return imageProcessFile{}, false
		}
		currentPath := filepath.Join(root.Name(), id)
		width, height, err := services.GetImageDimensions(currentPath)
		if err != nil {
			return imageProcessFile{}, false
		}
		file := imageProcessFile{
			original: &imageProcessFileInfo{ID: id, FileSize: fileInfo.FileSize, MimeType: fileInfo.MimeType, Width: width, Height: height},
			current: imageProcessFileInfo{
				ID:       fmt.Sprintf("%s_process_%s", id, gonanoid.Must(6)),
				FileSize: fileInfo.FileSize,
				MimeType: fileInfo.MimeType,
				Width:    width, Height: height,
			},
		}
		if err := u.CopyFile(root, id, file.current.ID); err != nil {
			zap.L().Error("image preprocessing failed", zap.String("file_id", id), zap.Error(err))
			_ = os.Remove(filepath.Join(root.Name(), file.current.ID))
			return imageProcessFile{}, false
		}
		return file, true
	})
	defer func() {
		lo.ForEach(imageProcessFileList, func(file imageProcessFile, _ int) {
			if strings.Contains(file.current.ID, "_process_") {
				_ = os.Remove(filepath.Join(root.Name(), file.current.ID))
			}
		})
	}()
	if len(imageProcessFileList) == 0 {
		return ErrNotFoundFile
	}

	// 第一步：遍历列表，执行预处理参数；mogrify 原地修改当前临时文件。
	if len(preArgs) > 0 {
		if isSuccess := lo.EveryBy(imageProcessFileList, func(file imageProcessFile) bool {
			currentPath := filepath.Join(root.Name(), file.current.ID)
			args := append([]string{}, preArgs...)
			args = append(args, currentPath)
			if _, err := services.ModifyImageWithMagick(args...); err != nil {
				zap.L().Error("image preprocessing failed", zap.String("file_id", file.original.ID), zap.Error(err))
				return false
			}
			return true
			// if err := updateImageProcessFileInfo(file, currentPath, file.current.MimeType); err != nil {
			// 	return err
			// }
		}); !isSuccess {
			return errors.New("image preprocessing failed")
		}

	}

	// 第二步：遍历列表，按配置把图片拼接为一个结果。
	appendArg, err := getMagickAppendArg(payload.Config)
	if err != nil {
		return err
	}
	if payload.Config.AppendEnabled && len(imageProcessFileList) > 1 {
		inputPaths := lo.Map(imageProcessFileList, func(file imageProcessFile, _ int) string {
			return filepath.Join(root.Name(), file.current.ID)
		})
		id := fmt.Sprintf("merge_process_%s", gonanoid.Must(6))
		appendPath := filepath.Join(root.Name(), id)
		args := append(inputPaths, appendArg...)
		args = append(args, strconv.Itoa(payload.Config.AppendOffset), "png:"+appendPath)
		if _, err := services.ConvertImageWithMagick(args...); err != nil {
			return err
		}
		lo.ForEach(inputPaths, func(path string, _ int) {
			_ = os.Remove(path)
		})
		imageProcessFileList = []imageProcessFile{{
			current: imageProcessFileInfo{
				ID:       id,
				MimeType: "image/png",
			},
		}}
	}

	// 第三步：遍历列表，统一做格式转换、压缩，并写入真实文件信息。
	for index := range imageProcessFileList {
		file, err := finalizeImageProcessFile(root, &imageProcessFileList[index], payload.Config, len(preArgs) > 0)
		if err != nil {
			return err
		}
		width, height, err := services.GetImageDimensions(file.current.ID)
		if err != nil {
			return err
		}
		standardFile, err := services.GenStandardFile(root, file.current.ID, file.current.MimeType)
		if err != nil {
			return err
		}
		file.current = imageProcessFileInfo{ID: standardFile.FileId, FileSize: standardFile.FileSize, MimeType: standardFile.MimeType, Width: width, Height: height}
	}

	resultFiles := lo.Map(imageProcessFileList, func(file imageProcessFile, _ int) map[string]any {
		return map[string]any{"original": file.original, "current": file.current}
	})
	return taskmodel.SetRedisTaskInfo(task.ResultWriter().TaskID(), map[string]any{
		"status": "success",
		"result": map[string]any{"files": resultFiles},
	})
}

func finalizeImageProcessFile(root *os.Root, file *imageProcessFile, config ImageProcessTaskConfig, preprocessed bool) (*imageProcessFile, error) {
	targetExt, err := imageTargetExt(file.current.MimeType, config)
	if err != nil {
		return nil, err
	}

	currentPath := filepath.Join(root.Name(), file.current.ID)

	if !config.ConvertEnabled && !config.CompressionEnabled && !preprocessed && file.original != nil {
		file.current = *file.original
		return file, nil
	}

	compressionArgs, err := getMagickCompressionArgs(config, targetExt)
	if err != nil {
		return nil, err
	}

	// 先转换格式，输出仍写入当前临时文件。
	if config.ConvertEnabled {
		sourceExt, err := imageTargetExt(file.current.MimeType, ImageProcessTaskConfig{})
		if err != nil {
			return nil, err
		}
		if sourceExt != targetExt {
			args := []string{currentPath}
			if targetExt == "jpg" || targetExt == "jpeg" {
				args = append(args, "-background", "white", "-flatten")
			}
			args = append(args, targetExt+":"+currentPath)
			if _, err := services.ConvertImageWithMagick(args...); err != nil {
				return nil, err
			}
		}
	}

	// 再对转换后的临时文件执行压缩。
	if config.CompressionEnabled && len(compressionArgs) > 0 {
		args := append(compressionArgs, currentPath)
		if _, err := services.ModifyImageWithMagick(args...); err != nil {
			return nil, err
		}
	}
	return file, nil
}

func getMagickPreProgressArgs(config ImageProcessTaskConfig) ([]string, error) {
	args := make([]string, 0, 10)

	if config.RemoveMetadata {
		args = append(args, "-strip")
	}

	if config.ResizeEnabled {
		switch strings.ToLower(config.ResizeMode) {
		case "fixed":
			if config.ResizeValue < 1 {
				return nil, fmt.Errorf("%w: resize_value must be positive", ErrInvalidImageConfig)
			}
			switch strings.ToLower(config.ResizeBy) {
			case "width":
				args = append(args, "-resize", fmt.Sprintf("%dx", config.ResizeValue))
			case "height":
				args = append(args, "-resize", fmt.Sprintf("x%d", config.ResizeValue))
			default:
				return nil, fmt.Errorf("%w: resize_by must be width or height", ErrInvalidImageConfig)
			}
		case "percent":
			if config.ResizePercent < 1 || config.ResizePercent > 100 {
				return nil, fmt.Errorf("%w: resize_percent must be between 1 and 100", ErrInvalidImageConfig)
			}
			args = append(args, "-resize", strconv.Itoa(config.ResizePercent)+"%")
		default:
			return nil, fmt.Errorf("%w: resize_mode must be fixed or percent", ErrInvalidImageConfig)
		}
	}

	switch config.Rotate {
	case 0:
	case 90, 180, 270:
		args = append(args, "-rotate", strconv.Itoa(config.Rotate))
	default:
		return nil, fmt.Errorf("%w: rotate must be 0, 90, 180, or 270", ErrInvalidImageConfig)
	}

	switch strings.ToLower(config.Flip) {
	case "", "none":
	case "horizontal":
		args = append(args, "-flop")
	case "vertical":
		args = append(args, "-flip")
	default:
		return nil, fmt.Errorf("%w: flip must be none, horizontal, or vertical", ErrInvalidImageConfig)
	}

	if config.Grayscale {
		args = append(args, "-colorspace", "Gray")
	}

	return args, nil
}

func getMagickAppendArg(config ImageProcessTaskConfig) ([]string, error) {
	if !config.AppendEnabled {
		return nil, nil
	}
	switch strings.ToLower(config.Append) {
	case "horizontal":
		return []string{"+smush"}, nil
	case "vertical":
		return []string{"-smush"}, nil
	default:
		return nil, fmt.Errorf("%w: append must be horizontal or vertical", ErrInvalidImageConfig)
	}
}

func imageTargetExt(mimeType string, config ImageProcessTaskConfig) (string, error) {
	if config.ConvertEnabled {
		ext := strings.ToLower(strings.TrimPrefix(config.TargetExt, "."))
		if !supportedImageExts[ext] {
			return "", fmt.Errorf("%w: unsupported target extension", ErrInvalidImageConfig)
		}
		return ext, nil
	}

	extensions, err := mime.ExtensionsByType(mimeType)
	if err != nil {
		return "", fmt.Errorf("%w: cannot determine image extension", ErrInvalidImageConfig)
	}
	for _, ext := range extensions {
		ext = strings.ToLower(strings.TrimPrefix(ext, "."))
		if ext == "jpeg" {
			return "jpg", nil
		}
		if supportedImageExts[ext] {
			return ext, nil
		}
	}
	return "", fmt.Errorf("%w: cannot determine image extension", ErrInvalidImageConfig)
}

func getMagickCompressionArgs(config ImageProcessTaskConfig, targetExt string) ([]string, error) {
	if !config.CompressionEnabled {
		return nil, nil
	}

	args := make([]string, 0, 4)
	if config.LossyCompression {
		if config.CompressionQuality < 1 || config.CompressionQuality > 100 {
			return nil, fmt.Errorf("%w: compression_quality must be between 1 and 100", ErrInvalidImageConfig)
		}
		args = append(args, "-quality", strconv.Itoa(config.CompressionQuality))
	}
	if config.LosslessCompression {
		if targetExt == "jpg" || targetExt == "jpeg" {
			return nil, fmt.Errorf("%w: lossless compression is not supported for JPEG", ErrInvalidImageConfig)
		}
		switch targetExt {
		case "webp":
			args = append(args, "-define", "webp:lossless=true")
		case "png":
			args = append(args, "-define", "png:compression-level=9")
		}
	}
	return args, nil
}

var supportedImageExts = map[string]bool{
	"jpg": true, "jpeg": true, "png": true, "gif": true, "webp": true,
	"apng": true, "avif": true, "jxl": true, "svg": true, "bmp": true,
	"tiff": true, "heic": true, "ico": true,
}
