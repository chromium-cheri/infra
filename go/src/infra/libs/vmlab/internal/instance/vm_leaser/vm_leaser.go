// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vmleaser

import (
	"context"
	"errors"
	"fmt"
	"os"

	vmlabpb "infra/libs/vmlab/api"
	vmleaserpb "infra/vm_leaser/api/v1"
	"infra/vm_leaser/client"
)

// vmLeaserInstanceApi implements api.InstanceApi.
//
// The struct itself doesn't need to be public.
type vmLeaserInstanceApi struct{}

// New constructs a new api.InstanceApi with VM Leaser Service backend.
func New() (vmlabpb.InstanceApi, error) {
	return &vmLeaserInstanceApi{}, nil
}

// envConfig returns a VM Leaser client config.
//
// The appropriate config is based on the environment the CLI leasing client
// wishes to connect to.
func envConfig(backendEnv vmlabpb.Config_VmLeaserBackend_Environment) *client.Config {
	switch backendEnv {
	case vmlabpb.Config_VmLeaserBackend_ENV_LOCAL:
		return client.LocalConfig()
	case vmlabpb.Config_VmLeaserBackend_ENV_STAGING:
		return client.StagingConfig()
	default:
		return client.ProdConfig()
	}
}

// Create takes a CreateVmInstanceRequest and returns a VmInstance.
//
// Create parses the CreateVmInstanceRequest into a LeaseVMRequest. A client
// connection is established with the VM Leaser service and the request is sent.
// The connected service (local/staging/production) is based on the Env config.
func (g *vmLeaserInstanceApi) Create(req *vmlabpb.CreateVmInstanceRequest) (*vmlabpb.VmInstance, error) {
	fmt.Fprintf(os.Stdout, "Trying to create VM using VM Leaser backend\n")
	vmLeaserBackend := req.GetConfig().GetVmLeaserBackend()
	if vmLeaserBackend == nil {
		return nil, fmt.Errorf("invalid argument: bad backend: want vmleaser, got %v", req.GetConfig())
	}

	ctx := context.Background()
	vmLeaser, err := client.NewClient(ctx, envConfig(vmLeaserBackend.GetEnv()))
	if err != nil {
		return nil, fmt.Errorf("failed to create new client: %w", err)
	}

	if err := vmLeaserBackend.GetVmRequirements().Validate(); err != nil {
		return nil, fmt.Errorf("invalid config argument: %w", err)
	}

	fmt.Fprintf(os.Stdout, "Calling VM Leaser service\n")
	rsp, err := vmLeaser.VMLeaserClient.LeaseVM(ctx, &vmleaserpb.LeaseVMRequest{
		LeaseDuration: vmLeaserBackend.GetLeaseDuration(),
		HostReqs:      vmLeaserBackend.GetVmRequirements(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to lease VM: %w", err)
	}

	return &vmlabpb.VmInstance{
		Name: rsp.GetLeaseId(),
		Ssh: &vmlabpb.AddressPort{
			Address: rsp.GetVm().GetAddress().GetHost(),
			Port:    rsp.GetVm().GetAddress().GetPort(),
		},
		Config: req.GetConfig(),
	}, nil
}

func (g *vmLeaserInstanceApi) Delete(ins *vmlabpb.VmInstance) error {
	return errors.New("not implemented")
}

func (g *vmLeaserInstanceApi) List(req *vmlabpb.ListVmInstancesRequest) ([]*vmlabpb.VmInstance, error) {
	return []*vmlabpb.VmInstance{}, errors.New("not implemented")
}
