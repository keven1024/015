package tasks

import "errors"

var (
	ErrNotFoundFile       = errors.New("NotFoundFile")
	ErrUnknown            = errors.New("Unknown")
	ErrInvalidImageConfig = errors.New("InvalidImageConfig")
)

type BaseFileTaskPayload struct {
	FileId string `json:"file_id"`
}

type RemoveFileTaskPayload struct {
	BaseFileTaskPayload
}

type RemoveUploadTaskPayload struct {
	BaseFileTaskPayload
}

type ShareNotifyTaskPayload struct {
	ShareId string `json:"share_id"`
	IP      string `json:"ip"`
}

type ImageProcessTaskPayload struct {
	FileIds []string               `json:"file_ids"` // 待处理的文件 ID 列表。
	Config  ImageProcessTaskConfig `json:"config"`   // 图片处理配置。
}

type ImageProcessTaskConfig struct {
	ConvertEnabled      bool   `json:"convert_enabled"`      // 是否启用格式转换。
	TargetExt           string `json:"target_ext"`           // 目标文件扩展名，例如 png、webp。
	RemoveMetadata      bool   `json:"remove_metadata"`      // 是否移除图片元数据。
	CompressionEnabled  bool   `json:"compression_enabled"`  // 是否启用压缩。
	LossyCompression    bool   `json:"lossy_compression"`    // 是否使用有损压缩。
	CompressionQuality  int    `json:"compression_quality"`  // 有损压缩质量，范围 1-100。
	LosslessCompression bool   `json:"lossless_compression"` // 是否使用无损压缩。
	ResizeEnabled       bool   `json:"resize_enabled"`       // 是否启用缩放。
	ResizeMode          string `json:"resize_mode"`          // 缩放模式：fixed 或 percent。
	ResizeBy            string `json:"resize_by"`            // 固定尺寸缩放依据：width 或 height。
	ResizeValue         int    `json:"resize_value"`         // 固定尺寸缩放值。
	ResizePercent       int    `json:"resize_percent"`       // 百分比缩放值，范围 1-100。
	Rotate              int    `json:"rotate"`               // 旋转角度：0、90、180 或 270。
	Flip                string `json:"flip"`                 // 翻转方向：none、horizontal 或 vertical。
	Grayscale           bool   `json:"grayscale"`            // 是否转换为灰度图。
	AppendEnabled       bool   `json:"append_enabled"`       // 是否启用多图拼接。
	Append              string `json:"append"`               // 拼接方向：horizontal 或 vertical。
	AppendOffset        int    `json:"append_offset"`        // 拼接偏移量，默认为 0。
}

type TranslateTextTaskPayload struct {
	Text     string `json:"text"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	Provider string `json:"provider"`
}
