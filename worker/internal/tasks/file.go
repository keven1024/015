package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"pkg/infra"
	filemodel "pkg/models/file"
	relationmodel "pkg/models/file_share_relational"
	pkgservices "pkg/services"
	"strings"
	"time"

	"github.com/hibiken/asynq"
)

func RemoveFile(ctx context.Context, task *asynq.Task) error {
	var payload RemoveFileTaskPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return err
	}
	fileInfo, err := filemodel.GetRedisFileInfo(payload.FileId)
	if err != nil {
		return err
	}
	// 如果文件是上传文件，则需要检查是否还有分享，考虑到比如文件转换这些一次性任务产生的文件需要销毁
	if fileInfo != nil && fileInfo.FileType == filemodel.FileTypeUpload {
		shareIDs, err := relationmodel.GetRedisFileShareRelational(payload.FileId)
		if err != nil {
			return err
		}
		if len(shareIDs) > 0 {
			return nil
		}
	}

	root, err := infra.GetUploadDir()
	if err != nil {
		return err
	}

	if err := filemodel.DelRedisFileInfo(payload.FileId); err != nil {
		return err
	}
	// 删除可能的文件路径
	if err := root.RemoveAll(payload.FileId); err != nil {
		return err
	}
	if err := root.RemoveAll(fmt.Sprintf("%s_tmp", payload.FileId)); err != nil {
		return err
	}
	return nil
}

func FileJanitor(_ context.Context, _ *asynq.Task) error {
	root, err := infra.GetUploadDir()
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck

	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close() //nolint:errcheck

	entries, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}

	allFileInfo, err := filemodel.GetRedisFileInfoAll()
	if err != nil {
		return err
	}

	// Case 1: 本地有但 fileInfoMap 無 → 直接刪除
	for _, entry := range entries {
		name := entry.Name()
		fileId := strings.TrimSuffix(name, "_tmp")
		if _, exists := allFileInfo[fileId]; !exists {
			if err := root.RemoveAll(name); err != nil {
				return err
			}
		}
	}

	// Case 2 & 3: 遍歷 fileInfoMap
	now := time.Now().Unix()
	for fileId, rawInfo := range allFileInfo {
		info, err := filemodel.JsonFileInfoToDomain(rawInfo)
		if err != nil {
			continue
		}

		// Case 2: init 狀態且已過期
		if info.FileType == filemodel.FileTypeInit && info.CreatedAt+info.Expire < now {
			if err := pkgservices.SetFileRemoveTask(fileId, 0); err != nil {
				return err
			}
			continue
		}

		// Case 3: 已完成上傳但無 share 關係
		if info.FileType == filemodel.FileTypeUpload {
			shareIDs, err := relationmodel.GetRedisFileShareRelational(fileId)
			if err != nil {
				return err
			}
			if len(shareIDs) == 0 {
				if err := pkgservices.SetFileRemoveTask(fileId, 0); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
