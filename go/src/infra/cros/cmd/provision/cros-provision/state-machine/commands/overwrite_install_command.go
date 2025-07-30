// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"
	"log"

	conf "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/provision/cros-provision/service"
)

type OverwriteInstallCommand struct {
	ctx context.Context
	cs  *service.CrOSService
}

func NewOverwriteInstallCommand(ctx context.Context, cs *service.CrOSService) *OverwriteInstallCommand {
	return &OverwriteInstallCommand{
		ctx: ctx,
		cs:  cs,
	}
}

func (c *OverwriteInstallCommand) Execute(log *log.Logger) error {
	log.Printf("Start OverwriteInstallCommand Execute")

	if c.cs.OverwritePayload == nil {
		log.Printf("skipping overwrite install, because none was specified.")
		return nil
	}
	log.Printf("OverwriteInstallCommand OverwritePayload Completed")

	if c.cs.OverwritePayload.HostType == conf.StoragePath_LOCAL || c.cs.OverwritePayload.HostType == conf.StoragePath_HOSTTYPE_UNSPECIFIED {
		return fmt.Errorf("only GS copying is implemented")
	}

	err := c.cs.Connection.PipeData(c.ctx, c.cs.OverwritePayload.GetPath(), "tar xf - -C /")
	if err != nil {
		return fmt.Errorf("failed to download and untar file, %w", err)
	}
	log.Printf("OverwriteInstallCommand OverwritePayload.GetPath() Completed")

	if err := c.cs.Connection.Restart(c.ctx); err != nil {
		return fmt.Errorf("failed to restart dut, %w", err)
	}
	log.Printf("OverwriteInstallCommand Restart Completed")
	log.Printf("InstallPartitionsCommand Success")
	return nil
}

func (c *OverwriteInstallCommand) Revert() error {
	return nil
}

func (c *OverwriteInstallCommand) GetErrorMessage() string {
	return "failed to overwrite install"
}

func (c *OverwriteInstallCommand) GetStatus() api.InstallResponse_Status {
	return api.InstallResponse_STATUS_PROVISIONING_FAILED
}

func (c *OverwriteInstallCommand) Retry() bool {
	return false
}
