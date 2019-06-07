// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/config"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/libs/skylab/swarming_tasker"
	"infra/cmd/cros_test_platform/internal/skylab_backend"
)

// SkylabBackend subcommand: Run a set of enumerated tests against skylab backend.
var SkylabBackend = &subcommands.Command{
	UsageLine: "skylab-backend",
	ShortDesc: "Run a set of enumerated tests against skylab backend.",
	LongDesc: `Run a set of enumerated tests against skylab backend.

	Placeholder only, not yet implemented.`,
	CommandRun: func() subcommands.CommandRun {
		c := &skylabBackendRun{}
		return c
	},
}

type skylabBackendRun struct {
	subcommands.CommandRunBase
}

// wrappedEnv implements swarming_tasker.Environment.
type wrappedEnv struct {
	config.Environment_Swarming
}

// SwarmingService implements swarming_tasker.Environment.
func (w wrappedEnv) SwarmingService() string {
	return w.Server
}

func (c *skylabBackendRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *skylabBackendRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	buf, err := ioutil.ReadAll(os.Stdin)
	if err != nil {
		return err
	}

	request := &steps.BackendRequest{}
	if err := proto.Unmarshal(buf, request); err != nil {
		return errors.Annotate(err, "unmarshal BackendRequest").Err()
	}

	if request.Environment == nil {
		return fmt.Errorf("request.Environment was nil")
	}
	if request.Environment.Swarming == nil {
		return fmt.Errorf("request.Environment.Swarming was nil")
	}
	swarmingEnv := *request.Environment.Swarming

	ctx := cli.GetContext(a, c, env)

	hClient, err := httpClient(ctx, request.Environment.Swarming)
	if err != nil {
		return err
	}

	client, err := swarming_tasker.New(ctx, hClient, wrappedEnv{swarmingEnv})
	if err != nil {
		return err
	}

	

	response, err := c.handleRequest(a.GetErr(), request, client)
	if err != nil {
		return err
	}
	outBuf, err := proto.Marshal(response)
	if err != nil {
		return errors.Annotate(err, "marshal BackendRequest").Err()
	}
	if _, err = a.GetOut().Write(outBuf); err != nil {
		return errors.Annotate(err, "writing response to stdout").Err()
	}
	return nil
}

func httpClient(ctx context.Context, env *config.Environment_Swarming) (*http.Client, error) {
	options := auth.Options{
		ServiceAccountJSONPath: env.AuthJsonPath,
		Scopes:                 []string{auth.OAuthScopeEmail},
		// TODO(akeshet): Do we need to specify ClientID and ClientSecret?
		// ClientID: "foo",
		// ClientSecret: "foo",
	}
	a := auth.NewAuthenticator(ctx, auth.OptionalLogin, options)
	c, err := a.Client()
	if err != nil {
		return nil, errors.Annotate(err, "failed to create HTTP client").Err()
	}
	return c, nil
}

func (c *skylabBackendRun) handleRequest(ctx contest.Context, output io.Writer, req *steps.BackendRequest, t *swarming_tasker.Client) (*steps.BackendResponse, error) {
	for _, test := range req.Enumeration.Tests {
		r := skylab_backend.NewTest(test)
		r.CreateTask(ctx, t
		fmt.Fprintf(output, "would have emitted task for %s", test.Name)
	}
	response := &steps.BackendResponse{}
	return response, nil
}
