// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/grpc"
)

const (
	// parallelsDlcID is the ID of the DLC containing Parallels.
	parallelsDlcID = "pita"
	// overallTimeout is the overall timeout to apply to the provision operation.
	overallTimeout = 20 * time.Minute
)

// Provision subcommand: Provision a DUT.
var Provision = &subcommands.Command{
	UsageLine: "provision -dut_name DUT_NAME -image_gs_path \"gs://chromeos-image-archive/eve-release/R86-13380.0.0\"",
	ShortDesc: "Provisions a DUT.",
	LongDesc:  `Provisions a DUT with the requested Chrome OS build.`,
	CommandRun: func() subcommands.CommandRun {
		c := &provisionRun{}
		c.Flags.StringVar(&c.dutName, "dut_name", "", "The resource name for the DUT")
		c.Flags.StringVar(&c.imageGsPath, "image_gs_path", "", "The Google Storage path (prefix) where images are located. For example, 'gs://chromeos-image-archive/eve-release/R86-13380.0.0'.")
		c.Flags.IntVar(&c.tlsPort, "tls_port", 7152, "The port on which to connect to TLS (default: 7152)")
		return c
	},
}

type provisionRun struct {
	subcommands.CommandRunBase

	authFlags authcli.Flags

	tlsPort     int
	dutName     string
	imageGsPath string
}

func (c *provisionRun) validateArgs() error {
	if c.dutName == "" {
		return errors.New("-dut_name is not specified")
	}
	if c.imageGsPath == "" {
		return errors.New("-image_gs_path is not specified")
	}
	if c.tlsPort <= 0 || c.tlsPort > 65535 {
		return fmt.Errorf("-tls_port is invalid, got %v, want 1-65535", c.tlsPort)
	}
	return nil
}

func (c *provisionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.validateArgs(); err != nil {
		logApplicationError(ctx, a, err)
		c.Flags.Usage()
		return 1
	}

	provisionCtx, cancel := context.WithDeadline(ctx, time.Now().Add(overallTimeout))
	defer cancel()
	if err := runTLSProvision(provisionCtx, c.dutName, c.imageGsPath, c.tlsPort); err != nil {
		logApplicationError(ctx, a, err)
		return 2
	}

	return 0
}

// logApplicationError logs the error returned to the entry function of an
// application.
func logApplicationError(ctx context.Context, a subcommands.Application, err error) {
	errors.Log(ctx, err)
	// Also log to error stream, since logs are directed at the main output
	// stream.
	fmt.Fprintln(a.GetErr(), err.Error())
}

// runTLSProvision provisions a DUT via the TLS API.
// See go/cros-tls go/cros-prover
func runTLSProvision(ctx context.Context, dutName, imageGsPath string, tlsPort int) error {
	cancelCtx := ctx
	if deadline, ok := ctx.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, deadline.Add(-1*time.Minute))
		defer cancel()
	}

	conn, err := grpc.Dial(fmt.Sprintf("localhost:%d", tlsPort), grpc.WithInsecure())
	if err != nil {
		return errors.Annotate(err, "dial TLS").Err()
	}
	defer conn.Close()

	c := tls.NewCommonClient(conn)

	op, err := c.ProvisionDut(ctx, &tls.ProvisionDutRequest{
		Name: dutName,
		Image: &tls.ProvisionDutRequest_ChromeOSImage{
			PathOneof: &tls.ProvisionDutRequest_ChromeOSImage_GsPathPrefix{
				GsPathPrefix: imageGsPath,
			},
		},
		DlcSpecs: []*tls.ProvisionDutRequest_DLCSpec{
			{Id: parallelsDlcID},
		},
	})
	if err != nil {
		// Errors here indicate a failure in starting the operation, not failure
		// in the provision attempt.
		return errors.Annotate(err, "start TLS Provision").Err()
	}

	cl := longrunning.NewOperationsClient(conn)
	op, err = waitForOp(ctx, cl, op.GetName())
	if err != nil {
		werr := errors.Annotate(err, "run TLS Provision").Err()
		if _, err := cl.CancelOperation(cancelCtx, &longrunning.CancelOperationRequest{
			Name: op.GetName(),
		}); err != nil {
			return errors.NewMultiError(werr, errors.Annotate(err, "cancel TLS Provision").Err())
		}
		return werr
	}
	if s := op.GetError(); s != nil {
		// Error here is a failure in the provision attempt.
		return fmt.Errorf("TLS Provision failed: (code: %d, message: %s, details: %s)", s.Code, s.Message, s.Details)
	}
	return nil
}

func waitForOp(ctx context.Context, client longrunning.OperationsClient, name string) (*longrunning.Operation, error) {
	// WaitOperation() can return before the provided timeout even though the
	// underlying operation is in progress. Thus, we must loop until timeout
	// ourselves.
	for {
		// WaitOperation respects timeout in the RPC Context as well as through
		// an explicit field in WaitOperationRequest. We depend on Context
		// cancellation for timeouts (like everywhere else in this codebase).
		// On timeout, WaitOperation() will return an appropriate error
		// response.
		op, err := client.WaitOperation(ctx, &longrunning.WaitOperationRequest{
			Name: name,
		})
		if err != nil {
			return op, err
		}
		if op.Done {
			return op, nil
		}
	}
}
