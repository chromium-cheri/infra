// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"net/url"
	"testing"

	"github.com/google/go-replayers/grpcreplay"

	"go.chromium.org/chromiumos/config/go/test/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
	"go.chromium.org/infra/cros/cmd/provision/cros-fw-provision/cli"
	firmwareservice "go.chromium.org/infra/cros/cmd/provision/cros-fw-provision/service"
	state_machine "go.chromium.org/infra/cros/cmd/provision/cros-fw-provision/state-machine"
)

func testCommon(t *testing.T, board, model string, cacheServer url.URL, requestPath, rpclogPath string) {
	log, _ := cli.SetUpLog(cli.DefaultLogDirectory)
	installProto, err := commonutils.ParseInstallRequest(requestPath)
	if err != nil {
		t.Fatal("Unable to parse InstallRequest proto: ", err)
	}
	rep, err := grpcreplay.NewReplayer(rpclogPath, nil)
	if err != nil {
		t.Fatal("Unable to start grpc replay: ", err)
	}
	defer rep.Close()
	conn, err := rep.Connection()
	ctx := context.Background()
	dutClient := api.NewDutServiceClient(conn)
	servoClient := api.NewServodServiceClient(conn)

	fws, _, err := firmwareservice.NewFirmwareService(
		ctx,
		dutClient,
		servoClient,
		cacheServer,
		board,
		model,
		false,
		installProto, nil,
		false,
	)
	if err != nil {
		t.Fatal("Unable to create NewFirmwareService: ", err)
	}
	for st := state_machine.NewFirmwarePrepareState(fws); st != nil; st = st.Next() {
		_, _, err = st.Execute(ctx, log)
		if err != nil {
			t.Fatal("State machine failed: ", err)
		}
	}
}

// TestScreebo verifies a scenario where the AP and EC are flashed from different branches.
func TestScreebo(t *testing.T) {
	cacheServer := url.URL{
		Scheme: "http",
		Host:   "10.128.176.210:8082",
	}
	testCommon(t, "rex", "screebo", cacheServer, "test_data/screebo.json", "test_data/screebo.grpclog")
}

// TestPasara verifies a scenario where the AP and EC are flashed from different versions in the same branch.
func TestPasara(t *testing.T) {
	cacheServer := url.URL{
		Scheme: "http",
		Host:   "10.128.176.210:8082",
	}
	testCommon(t, "dedede", "pasara", cacheServer, "test_data/pasara.json", "test_data/pasara.grpclog")
}
