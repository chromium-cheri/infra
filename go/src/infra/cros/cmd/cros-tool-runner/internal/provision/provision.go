// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package provision run provisioning for DUT.
package provision

import (
	"context"
	"fmt"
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
)

const (
	// TLW port.
	tlwPort = 7151

	// Dut service running port, docker info.
	crosDutContainerNameTemplate = "cros-dut-%s"

	// Provision service running port, docker info.
	crosProvisionContainerNameTemplate = "cros-provision-%s"

	// File names used to interact with provision-server CLI.
	inputFileName  = "in.json"
	outputFileName = "out.json"
)

// Result holds result data.
type Result struct {
	Out *api.CrosProvisionResponse
	Err error
}

// Run runs provisioning software dependencies per DUT.
func Run(ctx context.Context, device *api.CrosToolRunnerProvisionRequest_Device, inventoryServer *lab_api.IpEndpoint, crosDutContainer, crosProvisionContainer *build_api.ContainerImageInfo) *Result {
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
	if inventoryServer == nil {
		res.Err = errors.Reason("run provision: local address is not provided").Err()
		return res
	}
	dutName := res.Out.Id.GetValue()
	log.Printf("Preparing for provisioning of %q, with: %s", dutName, device.GetProvisionState())

	// Create separate network to run docker independent.
	log.Printf("--> Creating the network for %q ...", dutName)
	networkName := dutName
	defer docker.RemoveNetwork(ctx, networkName)
	if err := docker.CreateNetwork(ctx, networkName); err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	log.Printf("--> Network was created for %q ...", dutName)

	tlwAddr := getAddr(inventoryServer)
	log.Printf("--> Starting cros-dut service for %q ...", dutName)
	// Prepare required DUT-service and provision services.
	dutService, err := createDutService(ctx, crosDutContainer, dutName, tlwAddr, networkName)
	defer dutService.Remove(ctx)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	log.Printf("--> Container of cros-dut was started for %q", dutName)

	log.Printf("--> Creating the input file for cros-provision service for %q ...", dutName)
	// Create directory to provide input files and collect output files.
	// The directory will also has logs of the provisioning.
	dir, err := createProvisionInput(&api.CrosProvisionRequest{
		Dut:            device.GetDut(),
		ProvisionState: device.GetProvisionState(),
		DutServer: &lab_api.IpEndpoint{
			Address: dutService.Name,
			Port:    int32(dutService.ServicePort),
		},
		InventoryServer: inventoryServer,
	})
	defer func() {
		if dir != "" {
			//os.RemoveAll(dir)
		}
	}()
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	log.Printf("--> Starting cros-provision service for %q ...", dutName)
	provisionService, err := createProvisionService(ctx, crosProvisionContainer, dutName, networkName, dir)
	defer provisionService.Remove(ctx)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return res
	}
	log.Printf("--> Container of cros-provision was started for %q ...", dutName)
	log.Printf("--> Started cros-provision service for %q", dutName)

	resultFileName := path.Join(dir, outputFileName)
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

func getAddr(i *lab_api.IpEndpoint) string {
	return fmt.Sprintf("%s:%d", i.GetAddress(), i.GetPort())
}

// createDutService pulls and starts dut-service.
func createDutService(ctx context.Context, image *build_api.ContainerImageInfo, dutName, tlwAddr, networkName string) (*docker.Docker, error) {
	p, err := createImagePath(image)
	if err != nil {
		log.Printf("Create cros-dut service: %s", err)
	}
	d := &docker.Docker{
		Name:               fmt.Sprintf(crosDutContainerNameTemplate, dutName),
		RequestedImageName: p,
		// Fallback version used in case when main image fail to pull.
		FallbackImageName: "gcr.io/chromeos-bot/cros-dut:fallback",
		ExecCommand: []string{
			"cros-dut",
			"-dut_name", dutName,
			"-wiring_address", tlwAddr,
			"-port", "80",
		},
		ServicePort: 80,
		Detach:      true,
		Network:     networkName,
	}
	return startService(ctx, d)
}

// createProvisionService pulls and starts provision-service.
func createProvisionService(ctx context.Context, image *build_api.ContainerImageInfo, dutName, networkName string, tpmDir string) (*docker.Docker, error) {
	dockerResultDirName := "/tmp/provisionservice"
	p, err := createImagePath(image)
	if err != nil {
		log.Printf("Create cros-provision service: %s", err)
	}
	d := &docker.Docker{
		Name:               fmt.Sprintf(crosProvisionContainerNameTemplate, dutName),
		RequestedImageName: p,
		// Fallback version used in case when main image fail to pull.
		FallbackImageName: "gcr.io/chromeos-bot/cros-provision:fallback",
		ExecCommand: []string{
			"cros-provision",
			"cli",
			"-input", path.Join(dockerResultDirName, inputFileName),
			"-output", path.Join(dockerResultDirName, outputFileName),
		},
		Volumes: []string{
			fmt.Sprintf("%s:%s", tpmDir, dockerResultDirName),
		},
		Detach:  false,
		Network: networkName,
	}
	return startService(ctx, d)
}

// Create docker image path from ContainerImageInfo.
// Example or result: gcr.io/chromeos-bot/cros-provision:8835841547076258945
// Example of ContainerImageInfo:
// "cros-provision" : {
//   "repository" : { "hostname" : "gcr.io", "project" : "chromeos-bot" },
//   "name"       : "cros-provision",
//   "digest"     : "sha256:3e36d3622f5adad01080cc2120bb72c0714ecec6118eb9523586410b7435ae80",
//   "tags" : [
//     "8835841547076258945",
//     "amd64-generic-release.R96-1.2.3"
//   ]
// }
func createImagePath(i *build_api.ContainerImageInfo) (string, error) {
	if i.GetName() == "" {
		return "", errors.Reason("create image path: name is empty").Err()
	}
	if i.GetRepository() == nil {
		return "", errors.Reason("create image path: no repository info").Err()
	}
	r := i.GetRepository()
	if r.GetHostname() == "" || r.GetProject() == "" {
		return "", errors.Reason("create image path: repository info is missing").Err()
	}
	if len(i.GetTags()) == 0 {
		return "", errors.Reason("create image path: no tags found").Err()
	}
	// TODO: update logic ow to choose tags.
	tag := i.GetTags()[0]
	path := fmt.Sprintf("%s/%s/%s:%s", r.GetHostname(), r.GetProject(), i.GetName(), tag)
	log.Printf("Container image: %q", path)
	return path, nil
}

func startService(ctx context.Context, d *docker.Docker) (*docker.Docker, error) {
	if err := d.Remove(ctx); err != nil {
		log.Printf("Fail to clean up container %q. Error: %s", d.Name, err)
	}
	if err := d.PullImage(ctx); err != nil {
		return d, errors.Annotate(err, "start service").Err()
	}
	if err := d.Run(ctx); err != nil {
		return d, errors.Annotate(err, "start service").Err()
	}
	return d, nil
}

// createProvisionInput created input file for cros-provision.
func createProvisionInput(state *api.CrosProvisionRequest) (string, error) {
	dir, err := ioutil.TempDir("", "provision-result")
	if err != nil {
		log.Printf("Fail create dir: %s", err)
		return "", errors.Annotate(err, "create input").Err()
	}
	inputFilePath := path.Join(dir, inputFileName)
	f, err := os.Create(inputFilePath)
	if err != nil {
		return dir, errors.Annotate(err, "create input").Err()
	}
	defer f.Close()

	marshaler := jsonpb.Marshaler{}
	if err := marshaler.Marshal(f, state); err != nil {
		return dir, errors.Annotate(err, "create input").Err()
	}
	err = f.Close()
	return dir, errors.Annotate(err, "create input").Err()
}

// readProvisionOutput reads output file generated by cros-provision.
func readProvisionOutput(filePath string) (*api.CrosProvisionResponse, error) {
	r, err := os.Open(filePath)
	if err != nil {
		return nil, errors.Annotate(err, "read output").Err()
	}
	out := &api.CrosProvisionResponse{}
	err = jsonpb.Unmarshal(r, out)
	return out, errors.Annotate(err, "read output").Err()
}
