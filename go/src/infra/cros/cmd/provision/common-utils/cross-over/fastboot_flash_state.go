// "go.chromium.org/infra/cros/cmd/cft/common/gbb"// Copyright 2025 The Chromium Authors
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

// TODO: FastbootFlashState description
type FastbootFlashState struct {
	params *CrossOverParameters
}

func NewFastbootFlashState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootFlashState{
		params: params,
	}
}

func (s FastbootFlashState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Println("Executing " + s.Name())

	// TODO: flash images onto DUT using fastboot commands

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootFlashState) Next() commonutils.ServiceState {
	return NewValidateState(s.params)
}

func (s FastbootFlashState) Name() string {
	return ""
}

func (s FastbootFlashState) Retry() bool {
	return false
}
