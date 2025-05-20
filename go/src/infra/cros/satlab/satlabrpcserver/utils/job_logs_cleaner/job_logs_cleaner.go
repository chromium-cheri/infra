// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package job_logs_cleaner

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.chromium.org/infra/cros/satlab/satlabrpcserver/utils/task"
	"go.chromium.org/luci/common/logging"
)

// IBackgroundTasks represents an interface to monitor and retrieve the status of background tasks.
type IBackgroundTasks interface {
	Status(id string) (task.Status, bool)
}

// JobLogsCleaner handles the cleanup of job log files in a specified directory after a certain duration has passed.
// It ensures files related to still running tasks are not removed by interacting with IBackgroundTasks for task status.
type JobLogsCleaner struct {
	ctx             context.Context
	backgroundTasks IBackgroundTasks
	path            string
	duration        time.Duration
}

// New creates a new instance of JobLogsCleaner with specified context, background tasks, path, and duration.
func New(ctx context.Context, backgroundTasks IBackgroundTasks, path string, duration time.Duration) *JobLogsCleaner {
	return &JobLogsCleaner{
		ctx:             ctx,
		backgroundTasks: backgroundTasks,
		path:            path,
		duration:        duration,
	}
}

// Observe scans a directory for old log files and directories, checks their relevance, and removes them if eligible for cleanup.
func (j *JobLogsCleaner) Observe() {
	// Check if path exists
	if _, err := os.Stat(j.path); os.IsNotExist(err) {
		logging.Warningf(j.ctx, "Cleanup directory %s doesn't exist", j.path)
		return
	}

	// Read directory entries
	entities, err := os.ReadDir(j.path)
	if err != nil {
		logging.Errorf(j.ctx, "Cleanup job logs failed to read directory %s: %v", j.path, err)
		return
	}

	pattern := regexp.MustCompile(`^logs-task-([^./]+)(?:\.tar\.gz)?$`)

	// Process each entry
	for _, entity := range entities {
		// Get file info, skip if error
		info, err := entity.Info()
		if err != nil {
			logging.Errorf(j.ctx, "Cleanup job logs failed to get info for %s: %v", entity.Name(), err)
			continue // Skip this entry and move to the next one
		}

		// Skip if doesn't match our pattern or not old enough
		if !strings.HasPrefix(entity.Name(), "logs-task") || !info.ModTime().Add(j.duration).Before(time.Now()) {
			continue
		}

		// Extract task ID from filename
		matches := pattern.FindStringSubmatch(entity.Name())
		if len(matches) <= 1 {
			logging.Warningf(j.ctx, "Filename matched prefix but not pattern: %s", entity.Name())
			continue
		}

		id := matches[1]

		// Check if associated task is still running
		status, ok := j.backgroundTasks.Status(id)
		if ok && status.Status != task.Completed {
			logging.Infof(j.ctx, "Skipping deletion of %s: task %s is still running", entity.Name(), id)
			continue
		}

		// Construct proper path by joining components
		fullPath := filepath.Join(j.path, entity.Name())

		// Remove the item (file or directory)
		var removeErr error
		if info.IsDir() {
			removeErr = os.RemoveAll(fullPath)
			logging.Infof(j.ctx, "Deleted directory: %s", fullPath)
		} else {
			removeErr = os.Remove(fullPath)
			logging.Infof(j.ctx, "Deleted file: %s", fullPath)
		}

		if removeErr != nil {
			logging.Errorf(j.ctx, "Failed to delete %s: %v", fullPath, removeErr)
		}
	}
}
