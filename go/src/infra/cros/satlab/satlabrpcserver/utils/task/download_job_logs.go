// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cros/satlab/common/utils/collection"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
)

// DownloadJobLogsTask downloads job logs from GCS to the local filesystem.
type DownloadJobLogsTask struct {
	Id       string                  // Unique identifier for the task
	Payload  Payload                 // Contains download URLs and destination path
	Executor executor.IExecCommander // For executing shell commands

	priority int
	timeout  time.Duration
	index    int
}

// Payload defines the data needed for the download operation.
type Payload struct {
	Urls []DownloadJobUrl // URLs to download
	Path string           // Local destination path
}

// DownloadJobUrl represents a URL with a human-readable name.
type DownloadJobUrl struct {
	Name string `json:"name"` // Human-readable identifier
	Url  string `json:"url"`  // GCS URL to download
}

// folderExists checks if a directory exists at the specified path.
// It returns true if the path exists and is a directory.
func folderExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// DownloadLogs downloads files from GCS URLs to the local filesystem.
// It skips the download if the destination directory already exists.
// After download, it creates a metadata file with download information.
func DownloadLogs(ctx context.Context, executor executor.IExecCommander, task DownloadJobLogsTask) error {
	// Cleanup the old folder, ignore the error, if the folder doesn't exist
	os.RemoveAll(task.Payload.Path)

	// Create destination directory
	if err := os.MkdirAll(task.Payload.Path, 0755); err != nil {
		return err
	}

	// Deduplicate URLs
	var s []string
	for _, v := range task.Payload.Urls {
		if !collection.Contains(s, v.Url) {
			s = append(s, v.Url)
		}
	}

	// Build and execute gsutil command with parallel downloads
	cmd := "/gcloud/google-cloud-sdk/bin/gsutil -m cp -r "
	cmd = fmt.Sprintf("%s %s %s", cmd, strings.Join(s, " "), task.Payload.Path)
	c := exec.Command("/bin/sh", "-c", cmd)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	if err := c.Start(); err != nil {
		logging.Infof(ctx, "fail to start command: %s", cmd)
		return err
	}

	go func() {
		<-ctx.Done()
		pgid, err := syscall.Getpgid(c.Process.Pid)
		logging.Infof(ctx, "pgid: %d, pid: %d", pgid, c.Process.Pid)
		if err == nil {
			if err := syscall.Kill(-pgid, syscall.SIGKILL); err != nil {
				logging.Errorf(ctx, "can't kill background process")
				return
			}
		}
	}()

	err := c.Wait()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ctx.Err()
	} else if err != nil {
		return err
	}

	// Create metadata file
	if err := createMetadataFile(task); err != nil {
		return err
	}

	return nil
}

// createMetadataFile writes download information to a JSON file in the destination directory.
func createMetadataFile(task DownloadJobLogsTask) error {
	jsonData, err := json.Marshal(task.Payload)
	if err != nil {
		return err
	}

	return os.WriteFile(task.Payload.Path+"/metadata.json", jsonData, 0644)
}

// ID returns the task's unique identifier.
func (d *DownloadJobLogsTask) ID() string {
	return d.Id
}

// Execute runs the download task with the provided context.
func (d *DownloadJobLogsTask) Execute(ctx context.Context) error {
	return DownloadLogs(ctx, d.Executor, *d)
}

// Next returns a ZipJobLogTask to compress the downloaded logs.
func (d *DownloadJobLogsTask) Next() Task {
	return &ZipJobLogTask{
		Id:       d.Id,
		Path:     d.Payload.Path,
		Out:      Output,
		priority: d.priority - 1,
		timeout:  15 * time.Minute,
	}
}

// CurrentStatus returns the task's status as Downloading.
func (d *DownloadJobLogsTask) CurrentStatus() TaskStatus {
	return Downloading
}

// SetPriority sets the task's priority level.
func (d *DownloadJobLogsTask) SetPriority(priority int) {
	d.priority = priority
}

// Priority returns the task's priority level.
func (d *DownloadJobLogsTask) Priority() int {
	return d.priority
}

// SetIndex sets the task's position in the queue.
func (d *DownloadJobLogsTask) SetIndex(i int) {
	d.index = i
}

// Index returns the task's position in the queue.
func (d *DownloadJobLogsTask) Index() int {
	return d.index
}

// SetTimeout sets the maximum duration the task can run.
func (d *DownloadJobLogsTask) SetTimeout(timeout time.Duration) {
	d.timeout = timeout
}

// Timeout returns the maximum duration the task can run.
func (d *DownloadJobLogsTask) Timeout() time.Duration {
	return d.timeout
}
