package services

import "worker/internal/utils"

// ConvertImageWithMagick 使用 ImageMagick 执行图片转换或处理。
func ConvertImageWithMagick(args ...string) ([]byte, error) {
	return utils.RunCommand("convert", args...)
}

// ConvertImageWithJpegOptions 使用 jpegoptim 处理 JPEG 图片。
func ConvertImageWithJpegOptions(args ...string) ([]byte, error) {
	return utils.RunCommand("jpegoptim", args...)
}

// ConvertImageWithPngOptions 使用 pngquant 处理 PNG 图片。
func ConvertImageWithPngOptions(args ...string) ([]byte, error) {
	return utils.RunCommand("pngquant", args...)
}

// ConvertImageWithCwebp 使用 cwebp 处理静态 WebP 图片。
func ConvertImageWithCwebp(args ...string) ([]byte, error) {
	return utils.RunCommand("cwebp", args...)
}

// OptimizeImageWithOxipng 使用 oxipng 对 PNG 图片进行无损优化。
func OptimizeImageWithOxipng(args ...string) ([]byte, error) {
	return utils.RunCommand("oxipng", args...)
}

// ConvertImageWithHeifEnc 使用 heif-enc 编码 HEIC 或 AVIF 图片。
func ConvertImageWithHeifEnc(args ...string) ([]byte, error) {
	return utils.RunCommand("heif-enc", args...)
}

// OptimizeImageWithGifsicle 使用 gifsicle 处理 GIF 图片。
func OptimizeImageWithGifsicle(args ...string) ([]byte, error) {
	return utils.RunCommand("gifsicle", args...)
}
