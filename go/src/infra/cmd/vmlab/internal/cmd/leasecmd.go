// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/maruel/subcommands"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	"infra/cmd/vmlab/internal/config"
	"infra/cmd/vmlab/site"
	"infra/libs/vmlab"
	"infra/libs/vmlab/api"
	vmleaserpb "infra/vm_leaser/api/v1"
)

var LeaseCmd = &subcommands.Command{
	UsageLine: "lease",
	ShortDesc: "lease a virtual machine from given inputs",
	CommandRun: func() subcommands.CommandRun {
		c := &leaseRun{}
		c.envFlags.Register(&c.Flags)

		c.leaseFlags.register(&c.Flags)
		c.gcloudBackendFlags.register(&c.Flags)
		c.vmLeaserBackendFlags.register(&c.Flags)
		return c
	},
}

type leaseRun struct {
	subcommands.CommandRunBase
	envFlags site.EnvFlags

	leaseFlags
	gcloudBackendFlags
	vmLeaserBackendFlags
}

type leaseFlags struct {
	configName string

	expireAfter     int
	vmType          string
	swarmingBotName string

	json bool
}

type gcloudBackendFlags struct {
	gceImageProject string
	gceImageName    string
}

type vmLeaserBackendFlags struct {
	gceImage       string
	gceRegion      string
	gceProject     string
	gceNetwork     string
	gceSubnet      string
	gceMachineType string
	gceScope       string
	gceIpAddress   string
	gceDiskSize    int64
}

func (c *leaseFlags) register(f *flag.FlagSet) {
	f.StringVar(&c.configName, "config", "", "Config name to use. Only 'cts-prototype' and 'vm-leaser' are available.")
	f.IntVar(&c.expireAfter, "expire-after", -1, "The created VM instance should expire and be destroyed after given seconds. Not all backends support this.")
	f.StringVar(&c.swarmingBotName, "swarming-bot-name", "", "Name of the swarming bot. You can use the same name to do bulk cleanup for some backends.")
	f.BoolVar(&c.json, "json", false, "Output json result.")
}

func (c *gcloudBackendFlags) register(f *flag.FlagSet) {
	f.StringVar(&c.gceImageProject, "gce-image-project", "", "GCE image project, example: betty-cloud-prototype")
	f.StringVar(&c.gceImageName, "gce-image-name", "", "GCE image name, example: betty-arc-r-release-r112-15350-0-0")
}

func (c *vmLeaserBackendFlags) register(f *flag.FlagSet) {
	f.StringVar(&c.gceImage, "gce-image", "", "GCE image to use for VM creation. Example: projects/chrome-fleet-vm-leaser-dev/global/images/betty-arc-r-release")
	f.StringVar(&c.gceRegion, "gce-region", "us-central1-a", "GCE region where VM will reside. Default: us-central1-a")
	f.StringVar(&c.gceProject, "gce-project", "", "GCE project where VM will be created. Example: chrome-fleet-vm-leaser-dev")
	f.StringVar(&c.gceNetwork, "gce-network", "global/networks/default", "GCE network. Default: global/networks/default")
	f.StringVar(&c.gceSubnet, "gce-subnet", "", "GCE subnet. Default: default")
	f.StringVar(&c.gceMachineType, "gce-machine-type", "", "GCE machine type. Default: e2-medium")
	f.StringVar(&c.gceScope, "gce-scope", "", "GCE scope. Default: default")
	f.StringVar(&c.gceIpAddress, "gce-ip-addr", "", "GCE IP address to be assigned to the VM. If not specified, use ephemeral IP.")
	f.Int64Var(&c.gceDiskSize, "gce-disk-size", -1, "GCE disk size in GB. Specified as integer.")
}

func generateCreateRequest(createConfig *config.BuiltinConfig, c *leaseRun, tags map[string]string) (*api.CreateVmInstanceRequest, error) {
	switch provider := createConfig.ProviderId; provider {
	case api.ProviderId_GCLOUD:
		return generateGcloudCreateRequest(createConfig, c, tags)
	case api.ProviderId_VM_LEASER:
		return generateVmLeaserCreateRequest(c)
	default:
		return nil, errors.New("Cannot identify backend provider for given config.")
	}
}

func generateGcloudCreateRequest(createConfig *config.BuiltinConfig, c *leaseRun, tags map[string]string) (*api.CreateVmInstanceRequest, error) {
	if c.gcloudBackendFlags.gceImageProject == "" {
		return nil, errors.New("gce-image-project must be set.")
	}
	if c.gcloudBackendFlags.gceImageName == "" {
		return nil, errors.New("gce-image-name must be set.")
	}
	gcloudBackendConfig := proto.Clone(&createConfig.GcloudConfig).(*api.Config_GCloudBackend)
	gcloudBackendConfig.Image = &api.GceImage{
		Project: c.gcloudBackendFlags.gceImageProject,
		Name:    c.gcloudBackendFlags.gceImageName,
	}
	return &api.CreateVmInstanceRequest{
		Config: &api.Config{
			Backend: &api.Config_GcloudBackend{
				GcloudBackend: gcloudBackendConfig,
			},
		},
		Tags: tags,
	}, nil
}

func generateVmLeaserCreateRequest(c *leaseRun) (*api.CreateVmInstanceRequest, error) {
	fmt.Fprintf(os.Stdout, "Generating VM Leaser request\n")
	d, err := time.ParseDuration(fmt.Sprintf("%ds", c.expireAfter))
	if err != nil {
		return nil, fmt.Errorf("Invalid duration provided: %d", c.expireAfter)
	}

	return &api.CreateVmInstanceRequest{
		Config: &api.Config{
			Backend: &api.Config_VmLeaserBackend_{
				VmLeaserBackend: &api.Config_VmLeaserBackend{
					Env: c.envFlags.Env(),
					VmRequirements: &vmleaserpb.VMRequirements{
						GceImage:       c.vmLeaserBackendFlags.gceImage,
						GceRegion:      c.vmLeaserBackendFlags.gceRegion,
						GceProject:     c.vmLeaserBackendFlags.gceProject,
						GceNetwork:     c.vmLeaserBackendFlags.gceNetwork,
						GceMachineType: c.vmLeaserBackendFlags.gceMachineType,
						GceDiskSize:    c.vmLeaserBackendFlags.gceDiskSize,
					},
					LeaseDuration: durationpb.New(d),
				},
			},
		},
	}, nil
}

func (c *leaseRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if c.leaseFlags.configName == "" {
		fmt.Fprintln(os.Stderr, "Config name must be set.")
		return 1
	}
	createConfig, ok := config.ConfigMapping[c.leaseFlags.configName]
	if !ok {
		fmt.Fprintln(os.Stderr, "cannot find config.")
		return 1
	}
	tags := map[string]string{}
	if c.swarmingBotName != "" {
		tags["swarming-bot-name"] = c.swarmingBotName
	}

	// create request and communicate with backend
	request, err := generateCreateRequest(createConfig, c, tags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot generate request: %v", err)
		return 1
	}
	ins, err := vmlab.NewInstanceApi(createConfig.ProviderId)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot create instance: %v", err)
		return 1
	}
	createdInstance, err := ins.Create(request)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create instance: %v", err)
		return 1
	}

	// output
	if c.leaseFlags.json {
		if instanceJson, err := protojson.Marshal(createdInstance); err != nil {
			fmt.Fprintf(os.Stderr, "BUG! Instance created bug cannot convert output to josn: %v", err)
		} else {
			fmt.Println(string(instanceJson))
		}
	} else {
		fmt.Printf("Instance named %s created at ssh %s:%d\n", createdInstance.Name, createdInstance.Ssh.Address, createdInstance.Ssh.Port)
	}
	return 0
}
