package tasks_test

import (
	"context"
	"testing"

	workerTasks "worker/internal/tasks"

	"github.com/hibiken/asynq"
)

func TestProcessImageRejectsInvalidJSON(t *testing.T) {
	task := asynq.NewTask("file-image-convert", []byte(`{"file_ids":`))

	if err := workerTasks.ProcessImage(context.Background(), task); err == nil {
		t.Fatal("expected invalid JSON to be rejected")
	}
}

func TestProcessImageRejectsEmptyFileIDs(t *testing.T) {
	task := asynq.NewTask("file-image-convert", []byte(`{"file_ids": [], "config": {}}`))

	if err := workerTasks.ProcessImage(context.Background(), task); err == nil {
		t.Fatal("expected empty file_ids to be rejected")
	}
}

func TestProcessImageRejectsInvalidResizeConfig(t *testing.T) {
	task := asynq.NewTask("file-image-convert", []byte(`{
		"config": {
			"resize_enabled": true,
			"resize_mode": "fixed",
			"resize_by": "width",
			"resize_value": 0
		}
	}`))

	if err := workerTasks.ProcessImage(context.Background(), task); err == nil {
		t.Fatal("expected invalid resize config to be rejected")
	}
}
