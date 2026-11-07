package services

import (
	"errors"
	"fmt"
	"mime"
	"strconv"
	"strings"

	"worker/internal/utils"

	"github.com/samber/lo"
)

var ErrInvalidImageConfig = errors.New("InvalidImageConfig")

type ImageProcessTaskConfig struct {
	ConvertEnabled      bool   `json:"convert_enabled"`
	TargetExt           string `json:"target_ext"`
	RemoveMetadata      bool   `json:"remove_metadata"`
	CompressionEnabled  bool   `json:"compression_enabled"`
	LossyCompression    bool   `json:"lossy_compression"`
	CompressionQuality  int    `json:"compression_quality"`
	LosslessCompression bool   `json:"lossless_compression"`
	ResizeEnabled       bool   `json:"resize_enabled"`
	ResizeMode          string `json:"resize_mode"`
	ResizeBy            string `json:"resize_by"`
	ResizeValue         int    `json:"resize_value"`
	ResizePercent       int    `json:"resize_percent"`
	Rotate              int    `json:"rotate"`
	Flip                string `json:"flip"`
	Grayscale           bool   `json:"grayscale"`
	AppendEnabled       bool   `json:"append_enabled"`
	Append              string `json:"append"`
	AppendOffset        int    `json:"append_offset"`
}

// GetImageDimensions returns the width and height reported by ImageMagick.
func GetImageDimensions(path string) (int, int, error) {
	output, err := utils.RunCommand("convert", path, "-format", "%w %h", "info:")
	if err != nil {
		return 0, 0, err
	}
	dimensions := strings.Fields(string(output))
	if len(dimensions) != 2 {
		return 0, 0, fmt.Errorf("unable to read image dimensions")
	}
	width, err := strconv.Atoi(dimensions[0])
	if err != nil {
		return 0, 0, err
	}
	height, err := strconv.Atoi(dimensions[1])
	if err != nil {
		return 0, 0, err
	}
	return width, height, nil
}

func BuildImagePreprocessCmd(config ImageProcessTaskConfig, inputPath, targetPath string) (string, []string, error) {
	args := make([]string, 0, 10)

	if config.RemoveMetadata {
		args = append(args, "-strip")
	}

	if config.ResizeEnabled {
		switch strings.ToLower(config.ResizeMode) {
		case "fixed":
			if config.ResizeValue < 1 {
				return "", nil, fmt.Errorf("%w: resize_value must be positive", ErrInvalidImageConfig)
			}
			switch strings.ToLower(config.ResizeBy) {
			case "width":
				args = append(args, "-resize", fmt.Sprintf("%dx", config.ResizeValue))
			case "height":
				args = append(args, "-resize", fmt.Sprintf("x%d", config.ResizeValue))
			default:
				return "", nil, fmt.Errorf("%w: resize_by must be width or height", ErrInvalidImageConfig)
			}
		case "percent":
			if config.ResizePercent < 1 || config.ResizePercent > 100 {
				return "", nil, fmt.Errorf("%w: resize_percent must be between 1 and 100", ErrInvalidImageConfig)
			}
			args = append(args, "-resize", strconv.Itoa(config.ResizePercent)+"%")
		default:
			return "", nil, fmt.Errorf("%w: resize_mode must be fixed or percent", ErrInvalidImageConfig)
		}
	}

	switch config.Rotate {
	case 0:
	case 90, 180, 270:
		args = append(args, "-rotate", strconv.Itoa(config.Rotate))
	default:
		return "", nil, fmt.Errorf("%w: rotate must be 0, 90, 180, or 270", ErrInvalidImageConfig)
	}

	switch strings.ToLower(config.Flip) {
	case "", "none":
	case "horizontal":
		args = append(args, "-flop")
	case "vertical":
		args = append(args, "-flip")
	default:
		return "", nil, fmt.Errorf("%w: flip must be none, horizontal, or vertical", ErrInvalidImageConfig)
	}

	if config.Grayscale {
		args = append(args, "-colorspace", "Gray")
	}

	if len(args) == 0 {
		return "", nil, nil
	}
	args = append([]string{inputPath}, args...)
	args = append(args, targetPath)
	return "convert", args, nil
}

func BuildImageAppendCmd(config ImageProcessTaskConfig, inputPaths []string, targetPath string) (string, []string, error) {
	if !config.AppendEnabled {
		return "", nil, nil
	}
	switch strings.ToLower(config.Append) {
	case "horizontal":
		args := append([]string{}, inputPaths...)
		args = append(args, "+smush", strconv.Itoa(config.AppendOffset), "png:"+targetPath)
		return "convert", args, nil
	case "vertical":
		args := append([]string{}, inputPaths...)
		args = append(args, "-smush", strconv.Itoa(config.AppendOffset), "png:"+targetPath)
		return "convert", args, nil
	default:
		return "", nil, fmt.Errorf("%w: append must be horizontal or vertical", ErrInvalidImageConfig)
	}
}

var supportedImageExts = []string{
	"jpg", "jpeg", "png", "gif", "webp",
	"apng", "avif", "jxl", "svg", "bmp",
	"tiff", "heic", "ico",
}

func GetImageExtFromMime(mimeType string) (string, error) {
	exts, err := mime.ExtensionsByType(mimeType)
	if err != nil {
		return "", fmt.Errorf("%w: cannot determine image extension", ErrInvalidImageConfig)
	}
	ext, ok := lo.Find(lo.Map(exts, func(ext string, _ int) string {
		return strings.TrimPrefix(strings.ToLower(ext), ".")
	}), func(ext string) bool {
		return lo.Contains(supportedImageExts, ext)
	})
	if !ok {
		return "", fmt.Errorf("NotFound")
	}
	return lo.Ternary(ext == "jpeg", "jpg", ext), nil
}

func BuildImageConvertCmd(config ImageProcessTaskConfig, inputPath, targetPath string) (string, []string, error) {
	if !config.ConvertEnabled {
		return "", nil, nil
	}
	if !lo.Contains(supportedImageExts, config.TargetExt) {
		return "", nil, fmt.Errorf("%w: unsupported target extension", ErrInvalidImageConfig)
	}
	args := []string{inputPath}
	if lo.Contains([]string{"jpg", "jpeg"}, config.TargetExt) {
		args = append(args, "-background", "white", "-flatten")
	}
	args = append(args, config.TargetExt+":"+targetPath)
	return "convert", args, nil
}

func BuildImageCompressionCmd(config ImageProcessTaskConfig, targetExt, inputPath, targetPath string) (string, []string, error) {
	if !config.CompressionEnabled {
		return "", nil, nil
	}
	if lo.Contains([]string{"jpg", "jpeg"}, targetExt) && config.LossyCompression && config.LosslessCompression {
		return "", nil, fmt.Errorf("%w: lossy and lossless compression cannot both be enabled for JPEG", ErrInvalidImageConfig)
	}

	args := make([]string, 0, 4)
	// 有损压缩
	if config.LossyCompression {
		if config.CompressionQuality < 1 || config.CompressionQuality > 100 {
			return "", nil, fmt.Errorf("%w: compression_quality must be between 1 and 100", ErrInvalidImageConfig)
		}
		switch targetExt {
		case "png":
			return "pngquant", []string{
				"--force",
				"--quality=0-" + strconv.Itoa(config.CompressionQuality),
				"--output", targetPath, inputPath,
			}, nil
		case "jpg", "jpeg":
			return "mozjpeg", []string{
				"-quality", strconv.Itoa(config.CompressionQuality),
				"-optimize", "-progressive", "-outfile", targetPath, inputPath,
			}, nil
		case "gif":
			lossiness := 100 - config.CompressionQuality
			return "gifsicle", []string{"--optimize=3", "--lossy=" + strconv.Itoa(lossiness), inputPath, "--output", targetPath}, nil
		case "webp":
			return "cwebp", []string{"-q", strconv.Itoa(config.CompressionQuality), inputPath, "-o", targetPath}, nil
		case "avif":
			return "avifenc", []string{"-q", strconv.Itoa(min(config.CompressionQuality, 99)), inputPath, targetPath}, nil
		case "jxl":
			return "cjxl", []string{"-q", strconv.Itoa(min(config.CompressionQuality, 99)), inputPath, targetPath}, nil
		case "heic":
			return "heif-enc", []string{"-q", strconv.Itoa(min(config.CompressionQuality, 99)), "-o", targetPath, inputPath}, nil
		}
		args = append(args, "-quality", strconv.Itoa(config.CompressionQuality))
	}
	if config.LosslessCompression {
		switch targetExt {
		case "jpg", "jpeg":
			return "jpegoptim", []string{"--strip-none", inputPath}, nil
		case "png":
			return "oxipng", []string{"-o", "6", "--out", targetPath, inputPath}, nil
		case "gif":
			return "gifsicle", []string{"--optimize=3", inputPath, "--output", targetPath}, nil
		case "webp":
			return "cwebp", []string{"-lossless", "-z", "9", inputPath, "-o", targetPath}, nil
		case "avif":
			return "avifenc", []string{"--lossless", inputPath, targetPath}, nil
		case "jxl":
			return "cjxl", []string{"-d", "0", inputPath, targetPath}, nil
		case "svg":
			return "svgo", []string{inputPath, "-o", targetPath}, nil
		case "heic":
			return "heif-enc", []string{"-L", "-o", targetPath, inputPath}, nil
		}
	}
	if len(args) == 0 {
		return "", nil, nil
	}
	args = append([]string{inputPath}, args...)
	args = append(args, targetExt+":"+targetPath)
	return "convert", args, nil
}
