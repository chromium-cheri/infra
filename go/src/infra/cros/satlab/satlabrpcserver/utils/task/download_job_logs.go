// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package task

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"go.chromium.org/infra/cros/satlab/common/utils/collection"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
	"go.chromium.org/luci/common/logging"
)

type DownloadJobLogsTask struct {
	Id      string
	Payload Payload
}

type Payload struct {
	Urls []DownloadJobUrl
	Path string
}

type DownloadJobUrl struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func folderExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func DownloadLogs(ctx context.Context, executor executor.IExecCommander, task DownloadJobLogsTask) error {
	var s []string
	cmd := "/gcloud/google-cloud-sdk/bin/gsutil -m cp -r "

	if folderExists(task.Payload.Path) {
		return nil
	}

	if err := os.MkdirAll(task.Payload.Path, 0755); err != nil {
		return err
	}

	for _, v := range task.Payload.Urls {
		if !collection.Contains(s, v.Url) {
			s = append(s, v.Url)
		}
	}

	cmd = fmt.Sprintf("%s %s %s", cmd, strings.Join(s, " "), task.Payload.Path)
	logging.Infof(ctx, "executing command: %s", cmd)
	if stdoutStdError, err := executor.CombinedOutput(exec.CommandContext(ctx, "/bin/sh", "-c", cmd)); err != nil {
		logging.Errorf(ctx, "failed to execute command: %s, error: %v, stdout: %v", cmd, err, string(stdoutStdError))
		return err
	}

	if err := createMetadataFile(task); err != nil {
		return err
	}

	return nil
}

func createMetadataFile(task DownloadJobLogsTask) error {
	jsonData, err := json.Marshal(task.Payload)
	if err != nil {
		return err
	}
	if err := os.WriteFile(task.Payload.Path+"/metadata.json", jsonData, 0644); err != nil {
		return err
	}
	return nil
}
