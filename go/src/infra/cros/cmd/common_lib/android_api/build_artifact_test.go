// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androidapi

import (
	"context"
	"fmt"
	"testing"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

func TestDownloadZipArtifacts(t *testing.T) {
	if true {
		return
	}
	service, err := NewAndroidBuildService(context.Background(), Local, common.Prod)
	if err != nil {
		t.Errorf("NewAndroidBuildService error = %v", err)
	}

	reader, err := NewRemoteZipReader(service.BuildArtifactsService, "13254486", "test_suites_x86_64-trunk_staging", "latest", "android-dts.zip")
	if err != nil {
		t.Errorf("NewAndroidBuildService error = %v", err)
	}

	ff, err := reader.ListZipEntries(context.Background())
	if err != nil {
		t.Errorf("NewAndroidBuildService error = %v", err)
	}

	files, err := reader.DownloadArtifacts(context.Background(), "/tmp/", ff)
	if err != nil {
		t.Errorf("NewAndroidBuildService error = %v", err)
	}
	for _, file := range files {
		fmt.Println(file)
	}
}
