// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"infra/cros/cmd/common_lib/common"
	"log"
	"os"

	"go.chromium.org/chromiumos/config/go/test/api"
	server "go.chromium.org/chromiumos/test/ctpv2/common/server_template"
)

type ANTSPublishUpdater struct {
	TestPath string

	// Required Metadata information
	// InvocationID comes from the ATP Request.
	// InvocationID     string

	// For the initial version will this be populated dynamically or
	//  will it come from the ATP request.
	// ParentWorkUnitID string

	// P0 Metadata
	// AccountID string

	// P1 Metadata
	// LogsURL string
	// Board   string
	// Model   string
}

func (apu *ANTSPublishUpdater) executor(req *api.InternalTestplan, log *log.Logger) (*api.InternalTestplan, error) {
	log.Println("Executing ants publish request-updater filter")

	ctx := context.Background()
	dockerKeyFile, err := common.LocateFile([]string{common.LabDockerKeyFileLocation, common.VmLabDockerKeyFileLocation})
	if err != nil {
		log.Println(fmt.Errorf("unable to locate dockerKeyFile: %w", err))
	}

	apu.TestPath, err = processContainerPath(ctx, dockerKeyFile, apu.TestPath, "foil-test")
	if err != nil {
		return req, err
	}

	if err := GenerateDynamicUpdates(req, apu, log); err != nil {
		log.Printf("Error while generating dynamic updates, %s", err)
		return req, err
	}
	log.Println("Finished generating dyanmic updates.")

	return req, nil
}

func processContainerPath(ctx context.Context, creds, path, firestoreName string) (processedPath string, err error) {
	switch path {
	case common.LabelProd, common.LabelStaging:
		testContainer, err := common.FetchFilterFromFirestore(ctx, creds, path, firestoreName)
		if err != nil {
			return "", fmt.Errorf("failed to fetch %s, %w", firestoreName, err)
		}
		processedPath, err = common.CreateImagePath(testContainer.GetContainerInfo().GetContainer())
	default:
		processedPath = path
	}

	return
}

func main() {
	publishRequestUpdater := &ANTSPublishUpdater{}

	//  Hello!
	fs := flag.NewFlagSet("Run ants publish filter", flag.ExitOnError)
	fs.StringVar(&publishRequestUpdater.TestPath, "test-path", common.LabelProd, "SHA256 value for test container")

	//  Do we have any cli options to handle?

	//  Start the server
	err := server.ServerWithFlagSet(fs, publishRequestUpdater.executor, "request-updater")
	if err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}
