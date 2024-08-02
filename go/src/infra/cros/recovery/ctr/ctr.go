// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ctr

import (
	"context"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/tools/crostoolrunner"
	"infra/cros/recovery/dev"
	"infra/cros/recovery/internal/log"
)

type Info interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	// ConnectAddr() string
}

const (
	cipdTag = "prod"
	// Directory when CTR service will create a file.
	metadateDirName = "ctr_metadata"
)

func New(ctx context.Context, rootDir string) (Info, error) {
	metadataDir := filepath.Join(rootDir, metadateDirName)
	// Always try to clean up directory first to avoid data pollution.
	os.RemoveAll(metadataDir)
	if err := os.MkdirAll(metadataDir, 0755); err != nil {
		return nil, errors.Annotate(err, "new CTR: fail to create metadata dir").Err()
	}
	return &infoImpl{
		metadataDir: metadataDir,
	}, nil
}

type infoImpl struct {
	ctr           *crostoolrunner.CrosToolRunner
	metadataDir   string
	serverAddress string
}

func (c *infoImpl) Start(ctx context.Context) error {
	log.Infof(ctx, "Prepare start cros-tool-runner as service.")
	ctr := &crostoolrunner.CrosToolRunner{
		CtrCipdInfo: crostoolrunner.CtrCipdInfo{
			Version:        cipdTag,
			CtrCipdPackage: common.CtrCipdPackage,
			CtrTempDirLoc:  c.metadataDir,
		},
		EnvVarsToPreserve: common.DockerEnvVarsToPreserve(),
		// Do not use sudo when run on localhost.
		NoSudo: dev.IsActive(ctx),
	}
	if err := ctr.StartCTRServerAsync(ctx); err != nil {
		return errors.Annotate(err, "start CTR").Err()
	}
	log.Debugf(ctx, "CTR downloaded to: %s", ctr.CtrCipdInfo.CtrPath)
	c.ctr = ctr
	// Retrieve server address from metadata
	serverAddress, err := ctr.GetServerAddressFromServiceMetadata(ctx)
	if err != nil {
		return errors.Annotate(err, "start CTR").Err()
	}
	// Connect to server
	if _, err = ctr.ConnectToCTRServer(ctx, serverAddress); err != nil {
		return errors.Annotate(err, "start CTR").Err()
	}
	c.serverAddress = serverAddress
	log.Infof(ctx, "CTR started on the addr: %q", c.serverAddress)
	return nil
}

func (c *infoImpl) Stop(ctx context.Context) error {
	log.Infof(ctx, "Try to stop cros-tool-runner service...")
	return c.ctr.StopCTRServer(ctx)
}
