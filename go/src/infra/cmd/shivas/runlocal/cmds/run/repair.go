// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package run

import (
	"context"
	"fmt"
	"io/ioutil"
	"net/http"
	"os/exec"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/libs/skylab/autotest/hostinfo"
	inventoryclient "infra/libs/skylab/inventory/inventoryclient"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
)

const defaultAutoservPath = "./server/autoserv"
const defaultControlDir = "/tr"
const filePermissions = 0o644

var RepairCmd = &subcommands.Command{
	UsageLine: "repair",
	ShortDesc: "Run repair locally",
	LongDesc:  "Run repair locally",
	CommandRun: func() subcommands.CommandRun {
		c := &repair{}
		c.Flags.StringVar(&c.jobname, "jobname", "", "Local name for job")
		return c
	},
}

type repair struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags
	jobname   string
}

func (c *repair) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func hostInfoStorePath(controlDir string, hostname string) (string, error) {
	if controlDir == "" {
		return "", fmt.Errorf("controlDir cannot be empty")
	}
	if hostname == "" {
		return "", fmt.Errorf("hostname cannot be empty")
	}
	return fmt.Sprintf("%s/host_info_store/%s", controlDir, hostname), nil
}

func stringDefault(a string, b string) string {
	if a == "" {
		return b
	}
	return a
}

func firstWithDefault(a []string) string {
	if len(a) == 0 {
		return ""
	}
	return a[0]
}

func (c *repair) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace()
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}

	e := c.envFlags.Env()

	// TODO: don't hardcode everything
	return doRepairImpl(
		ctx,
		hc,
		defaultAutoservPath,
		firstWithDefault(args),
		"/tr",
		e.AdminService,
		e.InventoryService,
	)
}

func doRepairImpl(
	ctx context.Context,
	hc *http.Client,
	autoserv string,
	hostname string,
	controlDir string,
	adminService string,
	inventoryService string,
) error {
	if hc == nil {
		return fmt.Errorf("context cannot be nil")
	}
	if autoserv == "" {
		return fmt.Errorf("autoserv cannot be empty")
	}
	if hostname == "" {
		return fmt.Errorf("hostname cannot be empty")
	}
	if controlDir == "" {
		return fmt.Errorf("controlDir cannot be empty")
	}
	if adminService == "" {
		return fmt.Errorf("adminService cannot be empty")
	}

	invWithSVClient := fleet.NewInventoryPRPCClient(
		&prpc.Client{
			C:       hc,
			Host:    adminService,
			Options: site.DefaultPRPCOptions,
		},
	)

	invC := inventoryclient.NewInventoryClient(
		hc,
		inventoryService,
		nil,
	)

	g := hostinfo.NewGetter(invC, invWithSVClient)
	hiContents, err := g.GetContentsForHostname(ctx, hostname)
	if err != nil {
		return err
	}

	hiPath, err := hostInfoStorePath(controlDir, hostname)
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(hiPath, []byte(hiContents), filePermissions)
	if err != nil {
		return err
	}

	args := []string{
		autoserv,
		"-s",
		"--host-info-subdir",
		"host_info_store",
		"-m",
		hostname,
		"--lab",
		"True",
		"--local-only-host-info",
		"True",
		"-R",
		"-r",
		controlDir,
	}

	cmd := exec.Command(args[0], args[1:]...)
	err = cmd.Run()
	if err != nil {
		return err
	}
	return nil
}
