package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"

	filemodel "pkg/models/file"
	taskmodel "pkg/models/task"
	u "pkg/utils"
	"worker/internal/services"
	"worker/internal/utils"

	"github.com/hibiken/asynq"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"github.com/samber/lo"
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
		return fmt.Errorf("%w: file_ids must not be empty", services.ErrInvalidImageConfig)
	}

	root, err := u.GetUploadDir()
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck

	imageProcessFileList := make([]imageProcessFile, 0, len(payload.FileIds))
	defer func() {
		lo.ForEach(imageProcessFileList, func(file imageProcessFile, _ int) {
			if strings.Contains(file.current.ID, "_process_") {
				_ = os.Remove(filepath.Join(root.Name(), file.current.ID))
			}
		})
	}()
	for _, id := range payload.FileIds {
		if !u.VaildFileId(id) {
			return fmt.Errorf("%w: invalid file ID %q", ErrNotFoundFile, id)
		}
		fileInfo, err := filemodel.GetRedisFileInfo(id)
		if err != nil {
			return fmt.Errorf("get file info %q: %w", id, err)
		}
		if fileInfo == nil || fileInfo.FileType != filemodel.FileTypeUpload {
			return fmt.Errorf("%w: %s", ErrNotFoundFile, id)
		}
		currentPath := filepath.Join(root.Name(), id)
		width, height, err := services.GetImageDimensions(currentPath)
		if err != nil {
			return fmt.Errorf("get image dimensions for %q: %w", id, err)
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
			_ = os.Remove(filepath.Join(root.Name(), file.current.ID))
			return fmt.Errorf("copy image %q: %w", id, err)
		}
		imageProcessFileList = append(imageProcessFileList, file)
	}
	if len(imageProcessFileList) == 0 {
		return ErrNotFoundFile
	}

	// 第一步：遍历列表，执行预处理参数；mogrify 原地修改当前临时文件。
	preprocessed := false
	for _, file := range imageProcessFileList {
		inputPath := filepath.Join(root.Name(), file.original.ID)
		targetPath := filepath.Join(root.Name(), file.current.ID)
		preprocessCmd, args, err := services.BuildImagePreprocessCmd(payload.Config, inputPath, targetPath)
		if err != nil {
			return err
		}
		if len(args) > 0 {
			preprocessed = true
			if _, err := utils.RunCommand(preprocessCmd, args...); err != nil {
				return err
			}
		}
	}

	// 第二步：遍历列表，按配置把图片拼接为一个结果。
	if payload.Config.AppendEnabled && len(imageProcessFileList) > 1 {
		appendID := fmt.Sprintf("merge_process_%s", gonanoid.Must(6))
		appendPath := filepath.Join(root.Name(), appendID)
		inputPaths := lo.Map(imageProcessFileList, func(file imageProcessFile, _ int) string {
			return filepath.Join(root.Name(), file.current.ID)
		})
		appendCmd, args, err := services.BuildImageAppendCmd(payload.Config, inputPaths, appendPath)
		if err != nil {
			return err
		}
		if _, err := utils.RunCommand(appendCmd, args...); err != nil {
			return err
		}
		lo.ForEach(inputPaths, func(path string, _ int) {
			_ = os.Remove(path)
		})
		imageProcessFileList = []imageProcessFile{{
			current: imageProcessFileInfo{
				ID:       appendID,
				MimeType: "image/png",
			},
		}}
	}

	// 第三步：遍历列表，统一做格式转换、压缩，并写入真实文件信息。
	for index := range imageProcessFileList {
		file := &imageProcessFileList[index]
		path := filepath.Join(root.Name(), file.current.ID)
		convertCmd, convertArgs, err := services.BuildImageConvertCmd(payload.Config, path, path)
		if err != nil {
			return err
		}
		if len(convertArgs) > 0 {
			if _, err := utils.RunCommand(convertCmd, convertArgs...); err != nil {
				return err
			}
			mimeType := mime.TypeByExtension("." + payload.Config.TargetExt)
			if mimeType == "" {
				return fmt.Errorf("%w: cannot determine MIME type for extension %q", services.ErrInvalidImageConfig, payload.Config.TargetExt)
			}
			file.current.MimeType = mimeType
		}
		targetExt := payload.Config.TargetExt
		if targetExt == "" {
			mimeExt, err := services.GetImageExtFromMime(file.current.MimeType)
			if err != nil {
				return err
			}
			targetExt = mimeExt
		}
		compressionCmd, compressionArgs, err := services.BuildImageCompressionCmd(payload.Config, targetExt, path, path)
		if err != nil {
			return err
		}
		if len(compressionArgs) > 0 {
			if _, err := utils.RunCommand(compressionCmd, compressionArgs...); err != nil {
				return err
			}
		}

		width, height, err := services.GetImageDimensions(path)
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
	return taskmodel.SetRedisTaskInfo(task.ResultWriter().TaskID(), task.Type(), map[string]any{
		"data": map[string]any{"files": resultFiles},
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
