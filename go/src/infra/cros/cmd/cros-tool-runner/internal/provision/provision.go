// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package provision run provisioning for DUT.
package provision

import (
	"context"
	"io/ioutil"
	"log"
	"os"
	"path"

	"github.com/golang/protobuf/jsonpb"
	build_api "go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/chromiumos/config/go/test/api"
	lab_api "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/cros-tool-runner/internal/docker"
	"infra/cros/cmd/cros-tool-runner/internal/services"
)

// Result holds result data.
type Result struct {
	Out *api.CrosProvisionResponse
	Err error
}

// Run runs provisioning software dependencies per DUT.
func Run(ctx context.Context, device *api.CrosToolRunnerProvisionRequest_Device, crosDutContainer, crosProvisionContainer *build_api.ContainerImageInfo, token string) *Result {
	res := &Result{
		Out: &api.CrosProvisionResponse{
			Id: device.GetDut().GetId(),
			Outcome: &api.CrosProvisionResponse_Failure{
				Failure: &api.InstallFailure{
					Reason: api.InstallFailure_REASON_PROVISIONING_FAILED,
				},
			},
		},
	}
	if device == nil || device.GetProvisionState() == nil {
		res.Err = errors.Reason("run provision: DUT input is empty").Err()
		return res
	}
	dutName := res.Out.Id.GetValue()
	log.Printf("Preparing for provisioning of %q, with: %s", dutName, device.GetProvisionState())

	// Create separate network to run docker independent.
	log.Printf("--> Creating the network for %q ...", dutName)
	networkName := dutName + "_network"

	// Remove if network already exists
	if err := docker.RemoveNetwork(ctx, networkName); err != nil {
		log.Printf("Network %s removal failed: %s", networkName, err)
	}

	if err := docker.CreateNetwork(ctx, networkName); err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	defer func() {
		docker.RemoveNetwork(ctx, networkName)
	}()
	log.Printf("--> Network was created for %q ...", dutName)

	log.Printf("--> Starting cacheserver for %q ...", dutName)
	cacheserver, err := services.Createcacheserver(ctx, crosDutContainer, dutName, networkName, token)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	defer func() {
		cacheserver.Remove(ctx)
	}()
	log.Printf("--> Container of cacheserver was started for %q", dutName)

	log.Printf("--> Starting cros-dut service for %q ...", dutName)
	dutService, err := services.CreateDutService(ctx, crosDutContainer, dutName, networkName, token)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	defer func() {
		dutService.Remove(ctx)
	}()
	log.Printf("--> Container of cros-dut was started for %q", dutName)

	dir, err := ioutil.TempDir("", "provision-result")
	if err != nil {
		res.Err = errors.Annotate(err, "run provision: create temp dir").Err()
		return res
	}
	defer func() { os.RemoveAll(dir) }()

	log.Printf("--> Starting cros-provision service for %q ...", dutName)
	provisionReq := &api.CrosProvisionRequest{
		Dut:            device.GetDut(),
		ProvisionState: device.GetProvisionState(),
		DutServer: &lab_api.IpEndpoint{
			Address: dutService.Name,
			Port:    int32(dutService.ServicePort),
		},
	}
	provisionService, err := services.RunProvisionCLI(ctx, crosProvisionContainer, networkName, provisionReq, dir, token)
	// TODO: Remove this.
	//time.Sleep(10 * time.Second)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		// TODO: Remove this later
		// Read all log file info
		files, err := ioutil.ReadDir(dir)
		if err != nil {
			log.Printf("ReadDir failed!")
		} else {
			for _, f := range files {
				filePath := path.Join(dir, f.Name())
				fileContents, err := ioutil.ReadFile(filePath)
				if err != nil {
					log.Printf("Provision log file info at '%s' not found.", filePath)
				} else {
					log.Printf("Provision log file info at %s: %s", filePath, string(fileContents))
				}
			}
		}

		resultFileName := path.Join(dir, services.OutputFileName)
		if _, err := os.Stat(resultFileName); os.IsNotExist(err) {
			res.Err = errors.Reason("run provision: result not found").Err()
			return res
		}
		out, err := readProvisionOutput(resultFileName)
		if err != nil {
			res.Err = errors.Annotate(err, "run provision").Err()
			return res
		}
		log.Printf("Result file %s: found. %s", dutName, out)
		return res
	}
	defer func() {
		if provisionService != nil {
			provisionService.Remove(ctx)
		}
	}()
	log.Printf("--> Started cros-provision service for %q", dutName)

	resultFileName := path.Join(dir, services.OutputFileName)
	if _, err := os.Stat(resultFileName); os.IsNotExist(err) {
		res.Err = errors.Reason("run provision: result not found").Err()
		return res
	}
	out, err := readProvisionOutput(resultFileName)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	log.Printf("Result file %s: found. %s", dutName, out)
	if f := out.GetFailure(); f != nil {
		res.Out.Outcome = &api.CrosProvisionResponse_Failure{
			Failure: f,
		}
		res.Err = errors.Annotate(err, "run provision").Err()
	} else {
		res.Out.Outcome = &api.CrosProvisionResponse_Success{
			Success: &api.InstallSuccess{},
		}
		res.Err = nil
	}
	return res
}

// readProvisionOutput reads output file generated by cros-provision.
func readProvisionOutput(filePath string) (*api.CrosProvisionResponse, error) {
	r, err := os.Open(filePath)
	if err != nil {
		return nil, errors.Annotate(err, "read output").Err()
	}
	out := &api.CrosProvisionResponse{}
	err = jsonpb.Unmarshal(r, out)
	// TODO: Remove log.
	log.Printf("cros-provision response:" + out.String())
	return out, errors.Annotate(err, "read output").Err()
}
