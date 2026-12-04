package task

import (
	"context"
	"fmt"
	"pkg/infra"
	"time"

	"github.com/redis/rueidis"
)

func GetRedisTaskInfo(taskId string) (*map[string]any, error) {
	rdb := infra.GetRedisClient()
	ctx := context.Background()
	taskInfoData, err := rdb.Do(ctx, rdb.B().Get().Key(fmt.Sprintf("%s:%s", modelName, taskId)).Build()).ToString()
	if rueidis.IsRedisNil(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return JsonTaskInfoToDomain(taskInfoData)
}

func SetRedisTaskInfo(taskId, taskType string, taskInfo map[string]any) error {
	if taskType == "" {
		return fmt.Errorf("task type must not be empty")
	}
	rdb := infra.GetRedisClient()
	ctx := context.Background()
	taskInfo["type"] = taskType
	jsonData, err := DomainTaskInfoToJson(taskInfo)
	if err != nil {
		return err
	}
	return rdb.Do(
		ctx,
		rdb.B().Set().Key(fmt.Sprintf("%s:%s", modelName, taskId)).Value(jsonData).Ex(time.Hour).Build(),
	).Error()
}
