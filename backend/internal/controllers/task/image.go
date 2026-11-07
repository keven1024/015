package task

import (
	"encoding/json"

	u "pkg/utils"

	"github.com/labstack/echo/v5"
)

type ImageProcessRequest struct {
	FileIds []string       `json:"file_ids"`
	Config  map[string]any `json:"config"`
}

func HandleImageProcess(c *echo.Context) ([]byte, error) {
	r := new(ImageProcessRequest)
	if err := c.Bind(r); err != nil {
		return nil, err
	}
	if len(r.FileIds) == 0 {
		return nil, ErrInvalidRequest
	}
	for _, fileId := range r.FileIds {
		if !u.VaildFileId(fileId) {
			return nil, ErrInvalidRequest
		}
	}

	return json.Marshal(r)
}
