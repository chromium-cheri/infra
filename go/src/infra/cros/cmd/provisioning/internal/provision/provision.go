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
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/provisioning/internal/docker"
)

const (
	// Default port sed by TLW service.
	// The service is up always. No need to start.
	tlwPort = 7151

	// TODO(otabek@): Update ports and default tags.
	// Dut service running port, docker info.
	dutServerDockerImageRepo       = "gcr.io/chromeos-bot/dutserver"
	dutServerDefaultTag            = "local-otabek"
	dutServerContainerNameTemplate = "dut-service-%s"

	// TODO(otabek@): Update ports and default tags.
	// Provision service running port, docker info.
	provisionServerDockerImageRepo       = "gcr.io/chromeos-bot/provisionserver"
	provisionServerDefaultTag            = "local-otabek"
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
	log.Printf("Starting provisioning of %q", dutName)
	tlwAddr := fmt.Sprintf("%s:%d", localAddr, tlwPort)
	dockerTag := in.GetDockerTag()
	// Prepare required DUT-service and provision services.
	dutServiceDocker, err := startDutServiceDocker(dockerTag, dutName, tlwAddr)
	if err != nil {
		log.Printf("Fail with dut-service")
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	defer dutServiceDocker.CleanUp()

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
	provisionServiceDocker, err := startProvisionServiceDocker(dockerTag, dutName, tlwAddr, fmt.Sprintf("%s:%s", localAddr, dutServiceDocker.RunningPort), dir)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	defer provisionServiceDocker.CleanUp()
	// TODO(otabek@): return result to out.
	res.Out.Outcome = &api.DutOutput_Success{
		Success: &api.InstallSuccess{},
	}
	return
}

// startDutServiceDocker pulls and start dut-service docker.
func startDutServiceDocker(dockerTag, dutName, tlwAddr string) (*docker.Docker, error) {
	// Prepare and start DUT-service.
	d := &docker.Docker{
		ContainerName:    fmt.Sprintf(dutServerContainerNameTemplate, dutName),
		RepoPath:         dutServerDockerImageRepo,
		RequiredImageTag: dockerTag,
		DefaultImageTag:  dutServerDefaultTag,
		ExecCommand: []string{
			"dutserver",
			"-dut_name", dutName,
			"-wiring_address", tlwAddr,
			"-port", "80",
		},
		ServicePort: 80,
		Detach:      true,
	}
	if err := d.CleanUp(); err != nil {
		log.Printf("Fail to clean up container %q. Error: %s", d.ContainerName, err)
	}
	if err := d.PullImage(); err != nil {
		return nil, errors.Annotate(err, "start dut-service").Err()
	}
	if err := d.Start(); err != nil {
		return nil, errors.Annotate(err, "start dut-service").Err()
	}
	return d, nil
}

// startProvisionServiceDocker pulls and start provision-service docker.
func startProvisionServiceDocker(dockerTag, dutName, tlwAddr, dutServiceAddr, tpmDir string) (*docker.Docker, error) {
	inFile := fmt.Sprintf("/results/%s", provisionInputFileName)
	outFile := fmt.Sprintf("/results/%s", provisionOutputFileName)
	// Prepare and start Provision-service.
	d := &docker.Docker{
		ContainerName:    fmt.Sprintf(provisionServerContainerNameTemplate, dutName),
		RepoPath:         provisionServerDockerImageRepo,
		RequiredImageTag: dockerTag,
		DefaultImageTag:  provisionServerDefaultTag,
		ExecCommand: []string{
			"provisionserver",
			"-dut-name", dutName,
			"-dut-service-address", dutServiceAddr,
			"-wiring-service-address", tlwAddr,
			"-in-json", inFile, "-out-json", outFile,
			"&&", "cat", outFile,
		},
		Volumes: []string{
			fmt.Sprintf("%s:/results", tpmDir),
		},
	}
	if err := d.CleanUp(); err != nil {
		log.Printf("Fail to clean up container %q. Error: %s", d.ContainerName, err)
	}
	if err := d.PullImage(); err != nil {
		return nil, errors.Annotate(err, "start provision-service").Err()
	}
	if err := d.Start(); err != nil {
		return nil, errors.Annotate(err, "start provision-service").Err()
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
