// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package provision run provisioning for DUT.
package provision

import (
	"bytes"
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path"

	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/provisioning/internal/docker"
)

const (
	// Default port sed by TLW service.
	// The service is up always. No need to start.
	tlwPort = 7151

	// Dut service running port, docker info.
	dutServerDockerImageRepo       = "gcr.io/chromeos-bot/dutserver"
	dutServerContainerNameTemplate = "dut-service-%s"

	// Provision service running port, docker info.
	provisionServerDockerImageRepo       = "gcr.io/chromeos-bot/provisionserver"
	provisionServerContainerNameTemplate = "provision-service-%s"
	provisionInputFileName               = "in.json"
	provisionOutputFileName              = "out.json"
)

// Result holds result data from provisionign the DUT.
type Result struct {
	Out *api.DutOutput
	Err error
}

// Run runs provisioning software dependencies per DUT.
func Run(ctx context.Context, in *api.DutInput, localAddr string) (res *Result) {
	res = &Result{
		Out: &api.DutOutput{
			Id: in.GetId(),
			Outcome: &api.DutOutput_Failure{
				Failure: &api.InstallFailure{
					Reason: api.InstallFailure_REASON_PROVISIONING_FAILED,
				},
			},
		},
	}
	if in == nil || in.GetProvisionState() == nil {
		res.Err = errors.Reason("run provision: DUT input is empty").Err()
		return
	}
	if in == nil {
		res.Err = errors.Reason("run provision: DUT input is empty").Err()
		return
	}
	if localAddr == "" {
		res.Err = errors.Reason("run provision: local address is not provided").Err()
		return
	}
	dutName := in.GetId().GetValue()
	log.Printf("Starting provisioning of %q, with: %s", dutName, in.GetProvisionState())
	tlwAddr := fmt.Sprintf("%s:%d", localAddr, tlwPort)
	// Prepare required DUT-service and provision services.
	dutServiceDocker, err := startDutServiceDocker(ctx, in.GetDutService(), dutName, tlwAddr)
	defer dutServiceDocker.CleanUp(ctx)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	// Create directory to provide input files and collect output files.
	// The directory will also has logs of the provisioning.
	dir, err := createProvisionInput(in.GetProvisionState())
	defer func() {
		if dir != "" {
			os.RemoveAll(dir)
		}
	}()
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	provisionServiceDocker, err := startProvisionServiceDocker(ctx, in.GetProvisionService(), dutName, tlwAddr, fmt.Sprintf("%s:%s", localAddr, dutServiceDocker.RunningPort), dir)
	defer provisionServiceDocker.CleanUp(ctx)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	resultFileName := path.Join(dir, provisionOutputFileName)
	if _, err := os.Stat(resultFileName); os.IsNotExist(err) {
		res.Err = errors.Reason("run provision: result not found").Err()
		return
	}
	out, err := readOutput(resultFileName)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	if s := out.GetSuccess(); s != nil {
		res.Out.Outcome = &api.DutOutput_Success{
			Success: s,
		}
		res.Err = nil
	}
	if f := out.GetFailure(); f != nil {
		res.Out.Outcome = &api.DutOutput_Failure{
			Failure: f,
		}
		res.Err = errors.Annotate(err, "run provision").Err()
	}
	return
}

// startDutServiceDocker pulls and start dut-service docker.
func startDutServiceDocker(ctx context.Context, di *api.DutInput_DockerImage, dutName, tlwAddr string) (*docker.Docker, error) {
	// Prepare and start DUT-service.
	d := &docker.Docker{
		ContainerName:      fmt.Sprintf(dutServerContainerNameTemplate, dutName),
		RequestedImageName: docker.CreateImageNameFromDockerInfo(di, dutServerDockerImageRepo, docker.DefaultImageTag),
		FallbackImageName:  docker.CreateImageName(dutServerDockerImageRepo, docker.DefaultImageTag),
		ExecCommand: []string{
			"dutserver",
			"-dut_name", dutName,
			"-wiring_address", tlwAddr,
			"-port", "80",
		},
		ServicePort: 80,
		Detach:      true,
	}
	if err := d.CleanUp(ctx); err != nil {
		log.Printf("Fail to clean up container %q. Error: %s", d.ContainerName, err)
	}
	if err := d.PullImage(ctx); err != nil {
		return d, errors.Annotate(err, "start dut-service").Err()
	}
	if err := d.Start(ctx); err != nil {
		return d, errors.Annotate(err, "start dut-service").Err()
	}
	return d, nil
}

// startProvisionServiceDocker pulls and start provision-service docker.
func startProvisionServiceDocker(ctx context.Context, di *api.DutInput_DockerImage, dutName, tlwAddr, dutServiceAddr, tpmDir string) (*docker.Docker, error) {
	dockerResultDirName := "/tmp/provisionservice"
	inFile := path.Join(dockerResultDirName, provisionInputFileName)
	outFile := path.Join(dockerResultDirName, provisionOutputFileName)
	// Prepare and start Provision-service.
	d := &docker.Docker{
		ContainerName:      fmt.Sprintf(provisionServerContainerNameTemplate, dutName),
		RequestedImageName: docker.CreateImageNameFromDockerInfo(di, provisionServerDockerImageRepo, docker.DefaultImageTag),
		FallbackImageName:  docker.CreateImageName(provisionServerDockerImageRepo, docker.DefaultImageTag),
		ExecCommand: []string{
			"provisionserver", "cli",
			"-dut-name", dutName,
			"-dut-service-address", dutServiceAddr,
			"-wiring-service-address", tlwAddr,
			"-in-json", inFile, "-out-json", outFile,
		},
		Volumes: []string{
			fmt.Sprintf("%s:%s", tpmDir, dockerResultDirName),
		},
	}
	if err := d.CleanUp(ctx); err != nil {
		log.Printf("Fail to clean up container %q. Error: %s", d.ContainerName, err)
	}
	if err := d.PullImage(ctx); err != nil {
		return d, errors.Annotate(err, "start provision-service").Err()
	}
	if err := d.Start(ctx); err != nil {
		return d, errors.Annotate(err, "start provision-service").Err()
	}
	return d, nil
}

// saveOutput saves output data to the file.
func createProvisionInput(state *api.ProvisionState) (string, error) {
	dir, err := ioutil.TempDir("", "provision-result")
	if err != nil {
		log.Printf("Fail create dir: %s", err)
		return "", errors.Annotate(err, "create provision input").Err()
	}
	inputPath := path.Join(dir, provisionInputFileName)
	w, err := os.Create(inputPath)
	if err != nil {
		return dir, errors.Annotate(err, "save output").Err()
	}
	defer w.Close()

	marshaler := jsonpb.Marshaler{}
	if err := marshaler.Marshal(w, state); err != nil {
		return dir, errors.Annotate(err, "save output").Err()
	}
	return dir, nil
}

// readOutput reads  provision result output.
func readOutput(inputPath string) (*api.InstallCrosResponse, error) {
	out := &api.InstallCrosResponse{}
	b, err := ioutil.ReadFile(inputPath)
	if err != nil {
		return nil, errors.Annotate(err, "read input").Err()
	}
	err = jsonpb.Unmarshal(bytes.NewReader(b), out)
	return nil, errors.Annotate(err, "read input").Err()
}
