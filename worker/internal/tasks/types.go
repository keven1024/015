package tasks

import (
	"errors"

	"worker/internal/services"
)

var (
	ErrNotFoundFile = errors.New("NotFoundFile")
	ErrUnknown      = errors.New("Unknown")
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

type ImageProcessTaskConfig = services.ImageProcessTaskConfig

type TranslateTextTaskPayload struct {
	Text     string `json:"text"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	Provider string `json:"provider"`
}
