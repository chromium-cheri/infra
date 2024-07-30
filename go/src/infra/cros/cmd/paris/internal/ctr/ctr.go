// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ctr

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	// "infra/cros/cmd/common_lib/common"
	// "infra/cros/cmd/common_lib/tools/crostoolrunner"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

type Info struct {
	CTRPath     string
	MetadataDir string

	serviceRun *exec.Cmd

	// Metadata fields.
	metadataParsed bool
	servicePort    int
	serviceName    string
}

func (c *Info) Start(ctx context.Context) error {
	logging.Infof(ctx, "Prepare start cros-tool-runner as service.")
	// ctr := &crostoolrunner.CrosToolRunner{
	// 	CtrCipdInfo: crostoolrunner.CtrCipdInfo{
	// 		Version: "prod",
	// 		// CtrPath        string
	// 		CtrCipdPackage: common.CtrCipdPackage,
	// 		CtrTempDirLoc:  "/tmp",
	// 	},
	// 	EnvVarsToPreserve: common.DockerEnvVarsToPreserve(),
	// }
	// return ctr.StartCTRServer(ctx)

	// cmd := exec.CommandContext(ctx, c.CTRPath, "server", "--port", "0", "--export-metadata", c.MetadataDir)
	// stopService := func() {
	// 	if err := c.Stop(ctx); err != nil {
	// 		logging.Errorf(ctx, "Error from CTR: %s", err)
	// 	}
	// }
	// stderr, err := cmd.StderrPipe()
	// if err != nil {
	// 	stopService()
	// 	return errors.Annotate(err, "start cros-tool-runner").Err()
	// }
	// c.serviceRun = cmd
	// if err := c.serviceRun.Run(); err != nil {
	// 	return errors.Annotate(err, "start cros-tool-runner").Err()
	// }
	// go func() {
	// 	slurp, _ := io.ReadAll(stderr)
	// 	fmt.Printf("%s\n", slurp)

	// 	if err := cmd.Wait(); err != nil {
	// 		logging.Errorf(ctx, "CTR faild: %w", err)
	// 	}
	// 	logging.Infof(ctx, "CTR stoped")
	// }()
	// if err := c.parseMetadata(ctx); err != nil {
	// 	return errors.Annotate(err, "start cros-tool-runner").Err()
	// }
	// logging.Infof(ctx, "Service cros-tool-runner started %s:%s", c.serviceName, c.servicePort)
	return nil
}

func (c *Info) Stop(ctx context.Context) error {
	logging.Infof(ctx, "Try to stop cros-tool-runner service...")
	// return c.serviceRun.Cancel()
	return nil
}

const (
	contentSeparator    = "="
	metadateServicePort = "SERVICE_PORT"
	metadateServiceName = "SERVICE_NAME"
)

func (c *Info) parseMetadata(ctx context.Context) error {
	if c.metadataParsed {
		logging.Infof(ctx, "Service cros-tool-runner metadata already parsed.")
		return nil
	}
	f := filepath.Join(c.MetadataDir, ".cftmeta")
	file, err := os.Open(f)
	if err != nil {
		return errors.Annotate(err, "parse metadata: %s", f).Err()
	}
	defer file.Close()

	fileMap := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineParts := strings.Split(scanner.Text(), contentSeparator)
		if len(lineParts) != 2 {
			return errors.Reason("parse metadata: line %q cannot be split by %q", scanner.Text(), contentSeparator).Err()
		}
		fileMap[lineParts[0]] = lineParts[1]
	}
	if err := scanner.Err(); err != nil {
		return errors.Annotate(err, "parse metadata").Err()
	}
	if v, ok := fileMap[metadateServicePort]; !ok {
		return errors.Reason("parse metadata: missed key %q", metadateServicePort).Err()
	} else {
		port, err := strconv.Atoi(v)
		if err != nil {
			return errors.Annotate(err, "parse metadata").Err()
		}
		c.servicePort = port
	}
	if v, ok := fileMap[metadateServiceName]; !ok {
		return errors.Reason("parse metadata: missed key %q", metadateServiceName).Err()
	} else {
		c.serviceName = v
	}
	c.metadataParsed = true
	logging.Infof(ctx, "Service cros-tool-runner metadata parsed.")
	return nil
}
