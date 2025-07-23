// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"context"
	// "fmt"
	"log"

	// "time"

	"google.golang.org/protobuf/types/known/anypb"

	// storage_path "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	// labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

// TODO: FastbootImageState description
type FastbootImageState struct {
	params *CrossOverParameters
}

func NewFastbootImageState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootImageState{
		params: params,
	}
}

func (s FastbootImageState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Println("Executing " + s.Name())

	// TODO: fetch binary from server and convert to images

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootImageState) Next() commonutils.ServiceState {
	return NewFastbootFlashState(s.params)
}

func (s FastbootImageState) Name() string {
	return ""
}

func (s FastbootImageState) Retry() bool {
	return false
}
