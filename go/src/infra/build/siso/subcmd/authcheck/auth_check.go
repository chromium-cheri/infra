// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package authcheck provides auth_check subcommand.
package authcheck

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/google/subcommands"

	"go.chromium.org/infra/build/siso/auth/cred"
	"go.chromium.org/infra/build/siso/reapi"
)

func Cmd(authOpts cred.Options) *Command {
	return &Command{
		authOpts: authOpts,
	}
}

func (*Command) Name() string {
	return "auth-check"
}

func (*Command) Synopsis() string {
	return "prints current auth status"
}

func (*Command) Usage() string {
	return "Prints current auth status."
}

type Command struct {
	authOpts  cred.Options
	projectID string
	reopt     *reapi.Option
}

func (c *Command) SetFlags(flagSet *flag.FlagSet) {
	flagSet.StringVar(&c.projectID, "project", os.Getenv("SISO_PROJECT"), "cloud project ID. can set by $SISO_PROJECT")

	c.reopt = new(reapi.Option)
	c.reopt.RegisterFlags(flagSet, reapi.Envs("REAPI"))
}

func (c *Command) Execute(ctx context.Context, flagSet *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	if flagSet.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "position arguments not expected\n")
		return subcommands.ExitUsageError
	}
	credential, err := cred.New(ctx, c.authOpts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "auth error: %v\n", err)
		return subcommands.ExitFailure
	}
	fmt.Printf("Logged in by %s\n", credential.Type)
	if credential.Email != "" {
		fmt.Printf(" as %s\n", credential.Email)
	}
	c.reopt.UpdateProjectID(c.projectID)
	if c.reopt.IsValid() {
		client, err := reapi.New(ctx, credential, *c.reopt)
		fmt.Printf("use %s\n", c.reopt)
		if err != nil {
			fmt.Printf("access error: %v\n", err)
			return subcommands.ExitFailure
		}
		defer client.Close()
	}
	return subcommands.ExitSuccess
}
