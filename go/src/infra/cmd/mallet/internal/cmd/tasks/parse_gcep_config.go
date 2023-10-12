// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"
	"log"
	"os"

	"github.com/gogo/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	config "go.chromium.org/luci/gce/api/config/v1"

	commonFlags "infra/cmd/mallet/internal/cmd/cmdlib"
	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
)

var GcepConfig = &subcommands.Command{
	UsageLine: "gcep-config",
	ShortDesc: "gcep-config",
	CommandRun: func() subcommands.CommandRun {
		c := &gcepConfigRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.CommonFlags.Register(&c.Flags)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.targetFile, "target", "~/cr/data/config/configs/gce-provider/vms.cfg", "Path to target file.")
		return c
	},
}

type gcepConfigRun struct {
	subcommands.CommandRunBase
	commonFlags.CommonFlags
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	targetFile string
}

// Run initiates execution of local recovery.
func (c *gcepConfigRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// innerRun executes internal logic of control.
func (c *gcepConfigRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.targetFile == "" {
		return errors.Reason("target file is not provided").Err()
	}
	data, err := c.readFile()
	if err != nil {
		return errors.Annotate(err, "load target file").Err()
	}
	for vm := range data.GetVms() {
		fmt.Printf("VM: %v \n", vm)
	}
	log.Println("Files are equal!")
	return nil
}

func (c *gcepConfigRun) readFile() (*config.Configs, error) {
	jsonFile, err := os.Open(c.targetFile)
	if err != nil {
		return nil, errors.Annotate(err, "read file").Err()
	}
	defer jsonFile.Close()
	scv := &config.Configs{}
	if err := jsonpb.Unmarshal(jsonFile, scv); err != nil {
		return nil, errors.Annotate(err, "read file").Err()
	}
	log.Println("Finished parsing a file\n")
	return scv, nil
}
