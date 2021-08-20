// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package provision run provisioning for DUT.
package provision

import (
	"context"
	"fmt"
	"log"

	// "go.chromium.org/chromiumos/config/go/longrunning"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"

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
	// Prepare required DUT-service and provision services.
	dutServiceDocker, err := startDutServiceDocker(dutName, tlwAddr)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	defer dutServiceDocker.CleanUp()
	provisionServiceDocker, err := startProvisionServiceDocker(dutName, tlwAddr, fmt.Sprintf("%s:%s", localAddr, dutServiceDocker.RunningPort))
	if err != nil {
		res.Err = errors.Annotate(err, "run provision").Err()
		return
	}
	defer provisionServiceDocker.CleanUp()
	// Connect to provision service.
	provisioningConn, err := grpc.Dial(fmt.Sprintf("%s:%s", localAddr, provisionServiceDocker.RunningPort), grpc.WithInsecure())
	if err != nil {
		res.Err = errors.Annotate(err, "run provision: fail to connect").Err()
		return
	}
	ci := api.NewProvisionServiceClient(provisioningConn)
	if ci == nil {
		res.Err = errors.Annotate(err, "run provision: fail to connect").Err()
		return
	}
	// TODO(otabek@): Replace request by call provision state.
	req := &api.InstallCrosRequest{
		CrosImagePath:    in.GetProvisionState().GetSystemImage().GetSystemImagePath(),
		PreserveStateful: true,
	}
	// TODO(otabek@): Replace to call proper method.
	provisionRes, err := ci.InstallCros(ctx, req)
	if err != nil {
		res.Err = errors.Annotate(err, "run provision: call service").Err()
		return
	}
	if provisionRes.Done == true {
		log.Printf("Operation Done!")
	}
	log.Printf("Provisioning response: %s", provisionRes)
	if resErr := provisionRes.GetError(); resErr != nil {
		res.Err = errors.Reason("run provision: (code: %d, message: %+v, details: %s", resErr.Code, resErr.Message, resErr.Details).Err()
		return
	}
	// TODO(otabek@): return result to out.
	res.Out.Outcome = &api.DutOutput_Success{
		Success: &api.InstallSuccess{},
	}
	return
}

// startDutServiceDocker pulls and start dut-service docker.
func startDutServiceDocker(dutName, tlwAddr string) (*docker.Docker, error) {
	// Prepare and start DUT-service.
	d := &docker.Docker{
		ContainerName: fmt.Sprintf(dutServerContainerNameTemplate, dutName),
		RepoPath:      dutServerDockerImageRepo,
		// TODO(otabek@): Read version from request.
		RequiredImageTag: "",
		DefaultImageTag:  dutServerDefaultTag,
		ExecCommand: []string{
			"dutserver",
			"-dut_name", dutName,
			"-wiring_address", tlwAddr,
		},
		ServicePort: 80,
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
func startProvisionServiceDocker(dutName, tlwAddr, dutServiceAddr string) (*docker.Docker, error) {
	// Prepare and start Provision-service.
	d := &docker.Docker{
		ContainerName: fmt.Sprintf(provisionServerContainerNameTemplate, dutName),
		RepoPath:      provisionServerDockerImageRepo,
		// TODO(otabek@): Read version from request.
		RequiredImageTag: "",
		DefaultImageTag:  provisionServerDefaultTag,
		ExecCommand: []string{
			// TODO(otabek@): Add command line to start it
			"provisionserver",
			"-dut-name", dutName,
			"-dut-service-address", dutServiceAddr,
			"-wiring-address", tlwAddr,
		},
		ServicePort: 80,
	}
	if err := d.PullImage(); err != nil {
		return nil, errors.Annotate(err, "start provision-service").Err()
	}
	if err := d.Start(); err != nil {
		return nil, errors.Annotate(err, "start provision-service").Err()
	}
	return d, nil

}
