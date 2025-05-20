// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package job_logs_cleaner

import (
	"context"
	"os"
	"testing"
	"time"

	"go.chromium.org/infra/cros/satlab/satlabrpcserver/utils/task"
)

func setupTempFiles() (string, error) {
	dir, err := os.MkdirTemp("", "job_logs.path")
	if err != nil {
		return "", err
	}

	archivePath := dir + "/logs-task-123.tar.gz"
	err = os.WriteFile(archivePath, []byte("test"), 0644)

	folderPath := dir + "/logs-task-123"
	err = os.MkdirAll(folderPath, 0755)

	file := folderPath + "/file"
	err = os.WriteFile(file, []byte("test"), 0644)

	return dir, nil
}

func Test_CleanupAllSuccess(t *testing.T) {
	t.Parallel()
	dir, err := setupTempFiles()
	if err != nil {
		t.Fatalf("failed to setup temp files: %v", err)
	}
	defer os.RemoveAll(dir)

	ctx := context.Background()
	var mkBackgroundTask = new(task.MockBackgroundTasks)
	mkBackgroundTask.On("Status", "123").Return(task.Status{Status: task.Completed, Error: nil}, true)
	// To make the files and folder older than the duration.
	time.Sleep(time.Second)
	jobLogsCleaner := New(ctx, mkBackgroundTask, dir, time.Microsecond)

	jobLogsCleaner.Observe()

	entities, err := os.ReadDir(dir)
	if len(entities) != 0 {
		t.Errorf("failed to delete all files: %v\n", entities)
		return
	}
}

func Test_CleanupShouldSkipWhenTaskIsRunning(t *testing.T) {
	t.Parallel()
	dir, err := setupTempFiles()
	if err != nil {
		t.Fatalf("failed to setup temp files: %v", err)
	}
	defer os.RemoveAll(dir)

	ctx := context.Background()

	var mkBackgroundTask = new(task.MockBackgroundTasks)
	mkBackgroundTask.On("Status", "123").Return(task.Status{Status: task.Downloading, Error: nil}, true)
	// To make the files and folder older than the duration.
	time.Sleep(time.Second)
	jobLogsCleaner := New(ctx, mkBackgroundTask, dir, time.Microsecond)

	jobLogsCleaner.Observe()

	entities, err := os.ReadDir(dir)
	if len(entities) == 0 {
		t.Errorf("should keep all files\n")
		return
	}
}

func Test_CleanupShouldSkipWhenFilesAreNew(t *testing.T) {
	t.Parallel()
	dir, err := setupTempFiles()
	if err != nil {
		t.Fatalf("failed to setup temp files: %v", err)
	}
	defer os.RemoveAll(dir)

	ctx := context.Background()

	var mkBackgroundTask = new(task.MockBackgroundTasks)
	mkBackgroundTask.On("Status", "123").Return(task.Status{Status: task.Completed, Error: nil}, true)
	jobLogsCleaner := New(ctx, mkBackgroundTask, dir, time.Hour)

	jobLogsCleaner.Observe()

	entities, err := os.ReadDir(dir)
	if len(entities) == 0 {
		t.Errorf("should keep all files\n")
		return
	}
}
