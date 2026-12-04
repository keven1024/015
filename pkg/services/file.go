package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"time"

	"pkg/infra"

	"github.com/hibiken/asynq"
	"github.com/samber/lo"
	"github.com/spf13/cast"
)

func SetFileRemoveTask(fileId string, expire time.Duration) error {
	client, payload, err := getCreateTaskMetadata(fileId)
	if err != nil {
		return err
	}
	_, err = client.Enqueue(
		asynq.NewTask("file-remove", payload),
		asynq.ProcessIn(expire),
		asynq.TaskID(fileId),
		asynq.MaxRetry(0),
	)
	if !errors.Is(err, asynq.ErrTaskIDConflict) {
		return err
	}

	inspector := infra.GetQueueInspector()
	existing, err := inspector.GetTaskInfo("default", fileId)
	if err != nil {
		return err
	}
	if existing == nil || existing.Type != "file-remove" {
		return asynq.ErrTaskIDConflict
	}
	switch existing.State {
	case asynq.TaskStatePending, asynq.TaskStateScheduled, asynq.TaskStateRetry, asynq.TaskStateArchived:
		if err := inspector.DeleteTask("default", fileId); err != nil && !lo.ContainsBy([]error{asynq.ErrTaskNotFound, asynq.ErrQueueNotFound}, func(target error) bool {
			return errors.Is(err, target)
		}) {
			return err
		}
	default:
		return nil
	}
	_, err = client.Enqueue(
		asynq.NewTask("file-remove", payload),
		asynq.ProcessIn(expire),
		asynq.TaskID(fileId),
		asynq.MaxRetry(0),
	)
	return err
}

func SetUploadRemoveTask(fileId string, expire time.Duration) error {
	client, payload, err := getCreateTaskMetadata(fileId)
	if err != nil {
		return err
	}
	_, err = client.Enqueue(
		asynq.NewTask("upload-remove", payload),
		asynq.ProcessIn(expire),
		asynq.MaxRetry(0),
	)
	return err
}

func GetFileSliceList(fileId string, root *os.Root) ([]int, error) {
	files, err := fs.ReadDir(root.FS(), fmt.Sprintf("%s_%s", fileId, "tmp"))
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("%w: %w", ErrReadFileSliceDir, err)
	}
	fileSliceList := lo.FilterMap(files, func(file os.DirEntry, _ int) (int, bool) {
		index, err := cast.ToIntE(file.Name())
		return index, err == nil
	})
	sort.Ints(fileSliceList)
	return fileSliceList, nil
}

func getCreateTaskMetadata(fileId string) (*asynq.Client, []byte, error) {
	client := infra.GetQueueClient()
	payload, err := json.Marshal(map[string]any{
		"file_id": fileId,
	})
	if err != nil {
		return nil, nil, err
	}
	return client, payload, nil
}
