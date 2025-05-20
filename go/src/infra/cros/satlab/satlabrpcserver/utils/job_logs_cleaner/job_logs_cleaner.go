// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package job_logs_cleaner

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"go.chromium.org/infra/cros/satlab/satlabrpcserver/utils/task"
	"go.chromium.org/luci/common/logging"
)

type IBackgroundTasks interface {
	Status(id string) (task.Status, bool)
}

type JobLogsCleaner struct {
	ctx             context.Context
	backgroundTasks IBackgroundTasks
	path            string
	duration        time.Duration
}

func New(ctx context.Context, backgroundTasks IBackgroundTasks, path string, duration time.Duration) *JobLogsCleaner {
	return &JobLogsCleaner{
		ctx:             ctx,
		backgroundTasks: backgroundTasks,
		path:            path,
		duration:        duration,
	}
}

func (j *JobLogsCleaner) Observe() {
	entities, err := os.ReadDir(j.path)
	if err != nil {
		logging.Errorf(j.ctx, "cleanup job logs failed to read the directory: %v", err)
		return
	}

	pattern := regexp.MustCompile(`logs-task-([^./]+)(?:\.tar\.gz)?$`)

	for _, entity := range entities {
		info, err := entity.Info()
		if err != nil {
			logging.Errorf(j.ctx, "cleanup job logs failed to get info for: %s: %v", entity.Name(), err)
		}

		if strings.HasPrefix(entity.Name(), "logs-task") && info.ModTime().Add(j.duration).Before(time.Now()) {
			matches := pattern.FindStringSubmatch(entity.Name())
			if len(matches) > 1 {
				id := matches[1]
				status, ok := j.backgroundTasks.Status(id)
				// It means there is a background task is running with the id.
				// We skip to delete that folder and archive file.
				if ok && !status.Completed {
					logging.Infof(j.ctx, "cleanup job logs skipped to delete the folder: %s, because the task is still running", entity.Name())
					continue
				}

				if info.IsDir() {
					if err := os.RemoveAll(fmt.Sprintf("/%s/%s", j.path, entity.Name())); err != nil {
						logging.Errorf(j.ctx, "cleanup job logs failed to delete the folder: %s: %v", entity.Name(), err)
						continue
					}
					logging.Infof(j.ctx, "cleanup job logs deleted the folder: %s", entity.Name())
				}

				if strings.HasSuffix(entity.Name(), "tar.gz") {
					if err := os.Remove(fmt.Sprintf("/%s/%s", j.path, entity.Name())); err != nil {
						logging.Errorf(j.ctx, "cleanup job logs failed to delete the archive file: %s: %v", entity.Name(), err)
						continue
					}
					logging.Infof(j.ctx, "cleanup job logs deleted the archive file: %s", entity.Name())
				}
			}

		}
	}
}
