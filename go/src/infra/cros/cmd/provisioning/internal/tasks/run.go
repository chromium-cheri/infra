// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"bytes"
	"context"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/lucictx"

	"infra/cmdsupport/cmdlib"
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

	// for execution
	in      *api.ProvisionInput
	out     *api.ProvisionOutput
	localIp string
}

// Run executes the tool.
func (c *runCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if c.outputPath != "" {
		c.out = &api.ProvisionOutput{}
		defer c.saveOutputJsonpb()
	}
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *runCmd) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	ctx, err := useSystemAuth(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "inner run: read system auth").Err()
	}
	if err := c.readLocalAddress(); err != nil {
		return errors.Annotate(err, "inner run: read local addr").Err()
	}
	if c.inputPath == "" {
		if err := c.createInputFromParams(); err != nil {
			return errors.Annotate(err, "inner run: read local addr").Err()
		}
	} else {
		if err := c.readInputJsonpb(); err != nil {
			return errors.Annotate(err, "inner run").Err()
		}
	}
	for _, dutInfo := range c.in.GetDutInputs() {
		log.Printf("Start provisioning of %q", dutInfo.GetName())
	}
	return nil
}

func (c *runCmd) createInputFromParams() error {
	// TODO(otabek@): Add support by other params.
	return errors.Reason("create input from params: not implemented").Err()
}

// readInputJsonpb reads the jsonpb at path input data.
func (c *runCmd) readInputJsonpb() error {
	if c.inputPath == "" {
		return errors.Reason("read input jsonpb: path is not provided").Err()
	}
	b, err := ioutil.ReadFile(c.inputPath)
	if err != nil {
		return errors.Annotate(err, "read input jsonpb").Err()
	}
	return jsonpb.Unmarshal(bytes.NewReader(b), c.in)
}

// saveOutputJsonpb saves output data to the file.
func (c *runCmd) saveOutputJsonpb() error {
	if c.outputPath != "" {
		if err := writeJSONPb(c.outputPath, c.out); err != nil {
			return errors.Annotate(err, "save output").Err()
		}
	}
	return nil
}

func writeJSONPb(outFile string, payload proto.Message) error {
	dir := filepath.Dir(outFile)
	// Create the directory if it doesn't exist.
	if err := os.MkdirAll(dir, 0777); err != nil {
		return errors.Annotate(err, "write JSON pb").Err()
	}

	w, err := os.Create(outFile)
	if err != nil {
		return errors.Annotate(err, "write JSON pb").Err()
	}
	defer w.Close()

	marshaler := jsonpb.Marshaler{}
	if err := marshaler.Marshal(w, payload); err != nil {
		return errors.Annotate(err, "write JSON pb").Err()
	}
	return nil
}

// readLocalAddress read local IP of the host.
func (c *runCmd) readLocalAddress() error {
	cmd := exec.Command("ip", "route")
	awk := exec.Command("awk", "/default/ {print $3}")
	log.Printf("Read local address: %s", cmd.String())
	awk.Stdin, _ = cmd.StdoutPipe()
	var e, out bytes.Buffer
	cmd.Stderr = &e
	awk.Stdout = &out
	if err := awk.Start(); err != nil {
		return errors.Annotate(err, "read local address: fail start awk").Err()
	}
	if err := cmd.Run(); err != nil {
		log.Printf("Read local address: failed with %s", err)
		return errors.Annotate(err, "read local address").Err()
	}
	if err := awk.Wait(); err != nil {
		return errors.Annotate(err, "read local address: fail wait awk").Err()
	}
	c.localIp = strings.TrimSuffix(out.String(), "\n")
	log.Printf("Local address: %q", c.localIp)
	return nil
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
