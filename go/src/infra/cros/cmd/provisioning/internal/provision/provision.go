// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package provision run provisioning for DUT.
package provision

import (
	"context"
	"fmt"
	"log"
	"sync"

	"go.chromium.org/chromiumos/config/go/longrunning"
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
	dutServicePort                 = 5555
	dutServerDockerImageRepo       = "gcr.io/chromeos-bot/dutserver"
	dutServerDefaultTag            = "local-shapiroc"
	dutServerContainerNameTemplate = "dut-service-%s"

	// TODO(otabek@): Update ports and default tags.
	// Provision service running port, docker info.
	provisionServicePort                 = 7777
	provisionServerDockerImageRepo       = "gcr.io/chromeos-bot/provisionserver"
	provisionServerDefaultTag            = "local-shapiroc"
	provisionServerContainerNameTemplate = "dut-service-%s"
)

// Data holds info for provisioning.
// Create separate structure to visual provided data.
type Data struct {
	In        *api.DUTInput
	Out       *api.DUTOutput
	LocalAddr string
}

// Run runs provisioning software dependencies per DUT.
func Run(ctx context.Context, d *Data, wg *sync.WaitGroup) error {
	defer wg.Done()
	if d == nil || d.In == nil {
		return errors.Reason("run provision: input data is empty").Err()
	}
	tlwAddr := fmt.Sprintf("%s:%d", d.LocalAddr, tlwPort)
	// TODO(otabek@): Verify that provision request dat is provided. If not finish with success.
	dutName := d.In.GetId().GetValue()
	log.Printf("Starting provisioning of %q", dutName)
	// Prepare required DUT-service and provision services.
	dutServiceDocker, err := startDutServiceDocker(dutName, tlwAddr)
	if err != nil {
		return errors.Annotate(err, "run provision").Err()
	}
	defer dutServiceDocker.CleanUp()
	provisionServiceDocker, err := startProvisionServiceDocker(dutName, tlwAddr, dutServiceDocker)
	if err != nil {
		return errors.Annotate(err, "run provision").Err()
	}
	defer provisionServiceDocker.CleanUp()
	// Connect and call provision service.
	return d.callProvision(ctx, provisionServiceDocker.RunningAddr)
}

// callProvision creates client for provision service and call provisioning of the DUT.
func (d *Data) callProvision(ctx context.Context, addr string) error {
	provisioningConn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		return errors.Annotate(err, "start provision: fail to connect").Err()
	}
	ci := api.NewProvisionServiceClient(provisioningConn)
	if ci == nil {
		fmt.Printf("Client not created\n")
	}
	// TODO(otabek@): Create provision record.
	req := &api.InstallCrosRequest{}
	var res *longrunning.Operation
	// TODO(otabek@): Replace to call proper method.
	if res, err = ci.InstallCros(ctx, req); err != nil {
		fmt.Printf("Fail to start provisioning. Error: %s", err)
		return errors.Annotate(err, "start provision: call service").Err()
	}
	if res.Done == true {
		fmt.Printf("Operation Done!")
	}
	fmt.Printf("Result: %s", res.Result)
	// TODO(otabek@): return result to out.
	return nil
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
		ServicePort:      dutServicePort,
		ExecCommand: []string{
			"dutserver",
			"-dut_name", dutName,
			"-wiring_address", tlwAddr,
		},
	}
	if err := d.CleanUp(); err != nil {
		fmt.Printf("Fail to clean up container %q. Error: %s", d.ContainerName, err)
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
func startProvisionServiceDocker(dutName, tlwAddr string, dutServiceDocker *docker.Docker) (*docker.Docker, error) {
	// Prepare and start Provision-service.
	d := &docker.Docker{
		ContainerName: fmt.Sprintf(dutServerContainerNameTemplate, dutName),
		RepoPath:      provisionServerDockerImageRepo,
		// TODO(otabek@): Read version from request.
		RequiredImageTag: "",
		DefaultImageTag:  provisionServerDefaultTag,
		ServicePort:      provisionServicePort,
		ExecCommand: []string{
			// TODO(otabek@): Add command line to start it
			"provisionserver",
			"-dut-name", dutName,
			"-dut-service-address", dutServiceDocker.RunningAddr,
			"-wiring-address", tlwAddr,
		},
	}
	if err := d.PullImage(); err != nil {
		return nil, errors.Annotate(err, "start provision-service").Err()
	}
	if err := d.Start(); err != nil {
		return nil, errors.Annotate(err, "start provision-service").Err()
	}
	return d, nil

}
