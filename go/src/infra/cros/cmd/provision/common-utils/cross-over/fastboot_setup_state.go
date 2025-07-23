// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"context"
	"fmt"
	"log"

	// "time"

	"google.golang.org/protobuf/types/known/anypb"

	// storage_path "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	// labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	"go.chromium.org/infra/cros/cmd/cft/common/gbb"
	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

const (
	// 0x8 forces developer mode, 0x1 reduces dev screen delay
	// 0x8 | 0x1 == 0x9;
	gbbFlagsToSet = "+0x9" // mask keeps all other flags the same
	adbPort       = "5555"
)

// TODO: FastbootSetupState description
type FastbootSetupState struct {
	params *CrossOverParameters
}

func NewFastbootSetupState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootSetupState{
		params: params,
	}
}

func (s FastbootSetupState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Println("Executing " + s.Name())

	// TODO: implement logic to establish an ADB connection and modify GBB flags
	// current: attempt to adb connect usually works, but occassionally fails (times out)
	dutAddress := fmt.Sprintf("%s:%v", s.params.Dut.GetChromeos().GetSsh().GetAddress(), adbPort)
	if err := gbb.SetGBBFlags(ctx, log, dutAddress, gbbFlagsToSet); err != nil {
		err = fmt.Errorf("failed to set GBB flags: %w", err)
		return commonutils.WrapStringInAny(err.Error()), api.InstallResponse_STATUS_PROVISIONING_FAILED, err
	}

	log.Println("successfully set GBB flags")
	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootSetupState) Next() commonutils.ServiceState {
	return NewSetupUSBState(s.params)
}

func (s FastbootSetupState) Name() string {
	return "Fastboot Setup State"
}

func (s FastbootSetupState) Retry() bool {
	return false
}
