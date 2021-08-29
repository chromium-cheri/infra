// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"io/ioutil"
	"log"
	"net"
	"os"
	"path/filepath"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	config_go "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	lab_api "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/lucictx"
	"golang.org/x/sync/errgroup"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/provisioning/internal/provision"
)

// Run executes the provisioning for requested devices.
func Run(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "run",
		ShortDesc: "Run provisioning on devices",
		LongDesc:  "Run provisioning on devices",
		CommandRun: func() subcommands.CommandRun {
			c := &runCmd{}
			c.authFlags.Register(&c.Flags, authOpts)
			c.Flags.StringVar(&c.inputPath, "in-json", "", "Path that contains JSON file")
			c.Flags.StringVar(&c.outputPath, "out-json", "", "Path that will contain JSON file")
			return c
		},
	}
}

type runCmd struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	inputPath  string
	outputPath string
}

// Run executes the tool.
func (c *runCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	var out *api.ProvisionCliOutput
	var err error
	defer saveOutput(c.outputPath, out)
	if out, err = c.innerRun(ctx, a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *runCmd) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) (*api.ProvisionCliOutput, error) {
	var out *api.ProvisionCliOutput
	ctx, err := useSystemAuth(ctx, &c.authFlags)
	if err != nil {
		return out, errors.Annotate(err, "inner run: read system auth").Err()
	}
	localAddr, err := c.readLocalAddress()
	if err != nil {
		return out, errors.Annotate(err, "inner run: read local addr").Err()
	}
	req := &api.ProvisionCliInput{}
	if c.inputPath == "" {
		if err := c.createInputFromParams(req); err != nil {
			return out, errors.Annotate(err, "inner run: read local addr").Err()
		}
	} else {
		if err := readInput(c.inputPath, req); err != nil {
			return out, errors.Annotate(err, "inner run").Err()
		}
	}
	// TODO(otabek@): Listen signal to cancel execution by client.

	out = &api.ProvisionCliOutput{}
	// errgroup is rerun only first error but not stop execution of other
	// goroutine. If any provision fail it will wait till other finished.
	g, ctx := errgroup.WithContext(ctx)
	provisionResults := make([]*api.DutOutput, len(req.GetDutInputs()))
	// Each DUT will run in parallel execution.
	for i, dutInfo := range req.GetDutInputs() {
		// Creating local variable to scope the data.
		// https://golang.org/doc/faq#closures_and_goroutines
		i, dutInfo := i, dutInfo
		g.Go(func() error {
			result := provision.Run(ctx, dutInfo, localAddr)
			provisionResults[i] = result.Out
			return result.Err
		})
	}
	err = g.Wait()
	// Read all generated results for the output.
	for _, result := range provisionResults {
		out.DutOutputs = append(out.DutOutputs, result)
	}
	logOutput(out)
	return out, errors.Annotate(err, "inner run").Err()
}

func (c *runCmd) createInputFromParams(in *api.ProvisionCliInput) error {
	// TODO(otabek@): Replace with proper input generation.
	in.DutInputs = []*api.DutInput{
		{
			Id: &lab_api.Dut_Id{
				Value: "chromeos1-row4-rack1-host4",
			},
			DutService: &api.DutInput_DockerImage{
				Tag: "local-otabek",
			},
			ProvisionService: &api.DutInput_DockerImage{
				Tag: "local-otabek",
			},
			ProvisionState: &api.ProvisionState{
				SystemImage: &api.ProvisionState_SystemImage{
					Version: "R90-13816.25.0",
					SystemImagePath: &config_go.StoragePath{
						HostType: config_go.StoragePath_GS,
						Path:     "gs://chromeos-image-archive/lars-release/R90-13816.25.0",
					},
				},
				PreventReboot: false,
			},
		},
	}
	return nil
	// TODO(otabek@): Add support by other params.
	// return errors.Reason("create input from params: not implemented yet :)").Err()
}

// readInput reads the json at path input data.
func readInput(inputPath string, in *api.ProvisionCliInput) error {
	b, err := ioutil.ReadFile(inputPath)
	if err != nil {
		return errors.Annotate(err, "read input").Err()
	}
	err = jsonpb.Unmarshal(bytes.NewReader(b), in)
	return errors.Annotate(err, "read input").Err()
}

// saveOutput saves output data to the file.
func saveOutput(outputPath string, out *api.ProvisionCliOutput) error {
	if outputPath != "" && out != nil {
		dir := filepath.Dir(outputPath)
		// Create the directory if it doesn't exist.
		if err := os.MkdirAll(dir, 0777); err != nil {
			return errors.Annotate(err, "save output").Err()
		}
		w, err := os.Create(outputPath)
		if err != nil {
			return errors.Annotate(err, "save output").Err()
		}
		defer w.Close()

		marshaler := jsonpb.Marshaler{}
		if err := marshaler.Marshal(w, out); err != nil {
			return errors.Annotate(err, "save output").Err()
		}
	}
	return nil
}

// readLocalAddress read local IP of the host.
func (c *runCmd) readLocalAddress() (string, error) {
	faces, err := net.Interfaces()
	if err != nil {
		return "", errors.Annotate(err, "read local address").Err()
	}
	for _, i := range faces {
		addrs, err := i.Addrs()
		if err != nil {
			return "", errors.Annotate(err, "read local address").Err()
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			// TODO(otabek@): Add option to ork with IPv6 if we switched to it.
			ip = ip.To4()
			if ip == nil {
				continue // not an ipv4 address
			}
			log.Printf("Local IP address: %s", ip.String())
			return ip.String(), nil
		}
	}
	return "", errors.Reason("read local address: fail to find").Err()
}

func useSystemAuth(ctx context.Context, authFlags *authcli.Flags) (context.Context, error) {
	authOpts, err := authFlags.Options()
	if err != nil {
		return nil, errors.Annotate(err, "switching to system auth").Err()
	}

	authCtx, err := lucictx.SwitchLocalAccount(ctx, "system")
	if err == nil {
		// If there's a system account use it (the case of running on Swarming).
		// Otherwise default to user credentials (the local development case).
		authOpts.Method = auth.LUCIContextMethod
		return authCtx, nil
	}
	log.Printf("System account not found, err %s.\nFalling back to user credentials for auth.\n", err)
	return ctx, nil
}

func logOutput(out *api.ProvisionCliOutput) {
	s, err := json.MarshalIndent(out, "", "\t")
	if err != nil {
		log.Printf("Output: fail to print info. Error: %s", err)
	} else {
		log.Printf("Output:\n%s", s)
	}
}
