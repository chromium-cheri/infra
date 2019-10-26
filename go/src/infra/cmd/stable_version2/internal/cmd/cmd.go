// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	luciCipd "go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/common/errors"
	"infra/cmd/stable_version2/internal/site"
	cipd "infra/libs/cros/cipd"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const progName = "stable_version2"

// Update subcommand: Update stable_version2 tool.
var Update = &subcommands.Command{
	UsageLine: "update",
	ShortDesc: "update stable_version2 tool",
	LongDesc: `Update stable_version2 tool.

If you installed the stable_version2 tool as a part of lab tools, you should
use update_lab_tools instead of this.

This is just a thin wrapper around CIPD.`,
	CommandRun: func() subcommands.CommandRun {
		c := &updateRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}

type updateRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

func (c *updateRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *updateRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	d, err := executableDir()
	if err != nil {
		return err
	}
	root, err := findCIPDRootDir(d)
	if err != nil {
		return err
	}
	cmd := exec.Command("cipd", "ensure", "-root", root, "-ensure-file", "-")
	cmd.Stdin = strings.NewReader("chromiumos/infra/stable_version2/${platform} latest")
	cmd.Stdout = a.GetOut()
	cmd.Stderr = a.GetErr()
	if err := cmd.Run(); err != nil {
		return err
	}
	fmt.Fprintf(a.GetErr(), "%s: You may need to run stable_version2 login again after the update\n", progName)
	fmt.Fprintf(a.GetErr(), "%s: Run stable_version2 whoami to check login status\n", progName)
	return nil
}

// executableDir returns the directory the current executable came
// from.
func executableDir() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", errors.Annotate(err, "get executable directory").Err()
	}
	return filepath.Dir(p), nil
}

func findCIPDRootDir(dir string) (string, error) {
	a, err := filepath.Abs(dir)
	if err != nil {
		return "", errors.Annotate(err, "find CIPD root dir").Err()
	}
	for d := a; d != "/"; d = filepath.Dir(d) {
		if isCIPDRootDir(d) {
			return d, nil
		}
	}
	return "", errors.Reason("find CIPD root dir: no CIPD root above %s", dir).Err()
}

func isCIPDRootDir(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, ".cipd"))
	if err != nil {
		return false
	}
	return fi.Mode().IsDir()
}

// Version subcommand: Version stable_version2 tool.
var Version = &subcommands.Command{
	UsageLine: "version",
	ShortDesc: "print stable_version2 tool version",
	LongDesc:  "Print stable_version2 tool version.",
	CommandRun: func() subcommands.CommandRun {
		c := &versionRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}

type versionRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

func (c *versionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *versionRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	p, err := findStableVersion2Package()
	if err != nil {
		return err
	}
	ctx := context.Background()
	d, err := describe(ctx, p.Package, p.Pin.InstanceID)
	if err != nil {
		return err
	}

	fmt.Printf("Package:\t%s\n", p.Package)
	fmt.Printf("Version:\t%s\n", p.Pin.InstanceID)
	fmt.Printf("Updated:\t%s\n", d.RegisteredTs)
	fmt.Printf("Tracking:\t%s\n", p.Tracking)
	return nil
}

func findStableVersion2Package() (*cipd.Package, error) {
	d, err := executableDir()
	if err != nil {
		return nil, errors.Annotate(err, "find stable_version2 package").Err()
	}
	root, err := findCIPDRootDir(d)
	if err != nil {
		return nil, errors.Annotate(err, "find stable_version2 package").Err()
	}
	pkgs, err := cipd.InstalledPackages("stable_version2")(root)
	if err != nil {
		return nil, errors.Annotate(err, "find stable_version2 package").Err()
	}
	for _, p := range pkgs {
		if !strings.HasPrefix(p.Package, "chromiumos/infra/stable_version2/") {
			continue
		}
		return &p, nil
	}
	return nil, errors.Reason("find stable_version2 package: not found").Err()
}

const service = "https://chrome-infra-packages.appspot.com"

// describe returns information about a package instances.
func describe(ctx context.Context, pkg, version string) (*luciCipd.InstanceDescription, error) {
	opts := luciCipd.ClientOptions{
		ServiceURL:      service,
		AnonymousClient: http.DefaultClient,
	}
	client, err := luciCipd.NewClient(opts)
	if err != nil {
		return nil, errors.Annotate(err, "describe package").Err()
	}
	pin, err := client.ResolveVersion(ctx, pkg, version)
	if err != nil {
		return nil, errors.Annotate(err, "resolve version").Err()
	}
	d, err := client.DescribeInstance(ctx, pin, nil)
	if err != nil {
		return nil, errors.Annotate(err, "describe instance").Err()
	}
	return d, nil
}
