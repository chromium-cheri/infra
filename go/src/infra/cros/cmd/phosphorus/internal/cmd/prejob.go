// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang/protobuf/ptypes/duration"
	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/phosphorus"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/proto/google"
	"google.golang.org/genproto/googleapis/longrunning"
	"google.golang.org/grpc"

	"infra/cros/cmd/phosphorus/internal/autotest/atutil"
)

// Prejob subcommand: Run a prejob (e.g. provision) against a DUT.
var Prejob = &subcommands.Command{
	UsageLine: "prejob -input_json /path/to/input.json",
	ShortDesc: "Run a prejob against a DUT.",
	LongDesc: `Run a prejob against a DUT.

Provision the DUT via 'autoserv --provision' if desired provisionable labels
do not match the existing ones. Otherwise, reset the DUT via
'autosev --reset'`,
	CommandRun: func() subcommands.CommandRun {
		c := &prejobRun{}
		c.Flags.StringVar(&c.inputPath, "input_json", "", "Path that contains JSON encoded test_platform.phosphorus.PrejobRequest")
		c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to write JSON encoded test_platform.phosphorus.PrejobResponse to")
		return c
	},
}

type prejobRun struct {
	commonRun
}

func (c *prejobRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.validateArgs(); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return 1
	}

	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, args, env); err != nil {
		logApplicationError(ctx, a, err)
		return 1
	}
	return 0
}

func (c *prejobRun) innerRun(ctx context.Context, args []string, env subcommands.Env) error {
	var r phosphorus.PrejobRequest
	if err := readJSONPb(c.inputPath, &r); err != nil {
		return err
	}
	if err := validatePrejobRequest(r); err != nil {
		return err
	}

	if d := google.TimeFromProto(r.Deadline); !d.IsZero() {
		var c context.CancelFunc
		log.Printf("Running with deadline %s (current time: %s)", d, time.Now().UTC())
		ctx, c = context.WithDeadline(ctx, d)
		defer c()
	}
	ar, err := runPrejob(ctx, r)
	if err != nil {
		return err
	}
	return writeJSONPb(c.outputPath, c.response(ar))
}

func (c *prejobRun) response(r *atutil.Result) *phosphorus.PrejobResponse {
	var s phosphorus.PrejobResponse_State
	switch {
	case r.Success():
		s = phosphorus.PrejobResponse_SUCCEEDED
	case r.RunResult.Aborted:
		s = phosphorus.PrejobResponse_ABORTED
	default:
		s = phosphorus.PrejobResponse_FAILED
	}
	return &phosphorus.PrejobResponse{State: s}
}

func runPrejob(ctx context.Context, r phosphorus.PrejobRequest) (*atutil.Result, error) {
	if contains(r.ExistingProvisionableLabels, r.DesiredProvisionableLabels) {
		return runReset(ctx, r)
	}
	return runProvision(ctx, r)
}

func validatePrejobRequest(r phosphorus.PrejobRequest) error {
	missingArgs := getCommonMissingArgs(r.Config)

	if r.DutHostname == "" {
		missingArgs = append(missingArgs, "DUT hostname")
	}

	if len(missingArgs) > 0 {
		return fmt.Errorf("no %s provided", strings.Join(missingArgs, ", "))
	}

	return nil
}

// contains tests whether map y is contained within map x.
func contains(x, y map[string]string) bool {
	for k, v := range y {
		if x[k] != v {
			return false
		}
	}
	return true
}

// runProvisions provisions a single host. It is a wrapper around
// `autoserv --provision`. It cannot modify its point arguments.
func runProvision(ctx context.Context, r phosphorus.PrejobRequest) (*atutil.Result, error) {
	j := getMainJob(r.Config)
	var labels []string
	for k, v := range r.DesiredProvisionableLabels {
		labels = append(labels, k+":"+v)
	}
	subDir := fmt.Sprintf("provision_%s", r.DutHostname)
	fullPath := filepath.Join(r.Config.Task.ResultsDir, subDir)
	p := &atutil.Provision{
		Host:       r.DutHostname,
		Labels:     labels,
		ResultsDir: fullPath,
	}
	ar, err := atutil.RunAutoserv(ctx, j, p, os.Stdout)
	if err != nil {
		return nil, errors.Annotate(err, "run provision").Err()
	}
	return ar, nil
}

// runProvisions provisions a single host. It is a wrapper around
// `autoserv --reset`.
func runReset(ctx context.Context, r phosphorus.PrejobRequest) (*atutil.Result, error) {
	j := getMainJob(r.Config)
	subDir := fmt.Sprintf("prejob_%s", r.DutHostname)
	fullPath := filepath.Join(r.Config.Task.ResultsDir, subDir)
	a := &atutil.AdminTask{
		Host:       r.DutHostname,
		ResultsDir: fullPath,
		Type:       atutil.Reset,
	}
	ar, err := atutil.RunAutoserv(ctx, j, a, os.Stdout)
	if err != nil {
		return nil, errors.Annotate(err, "run reset").Err()
	}
	return ar, nil
}

type tlsConfig struct {
	Port int
}

// runTLSProvision provisions a DUT via the TLS API.
// See go/cros-tls go/cros-prover
//
// Errors returned from the actual provision operation are interpreted into
// the response. An error is returned for failure modes that can not be mapped
// to a response.
func runTLSProvision(ctx context.Context, r phosphorus.PrejobRequest, tc tlsConfig) (*phosphorus.PrejobResponse, error) {
	p, err := gsPathToImage(r.DesiredProvisionableLabels)
	if err != nil {
		return nil, errors.Annotate(err, "run TLS Provision").Err()
	}
	req := tls.ProvisionRequest{
		Name: r.DutHostname,
		Image: &tls.ProvisionRequest_ChromeOSImage{
			PathOneof: &tls.ProvisionRequest_ChromeOSImage_GsPathPrefix{
				GsPathPrefix: p,
			},
		},
	}

	conn, err := grpc.Dial(fmt.Sprintf("localhost:%d", tc.Port), grpc.WithInsecure())
	if err != nil {
		return nil, errors.Annotate(err, "run TLS Provision").Err()
	}
	defer conn.Close()

	c := tls.NewCommonClient(conn)

	op, err := c.Provision(ctx, &req)
	if err != nil {
		// Errors here indicate a failure in starting the operation, not failure
		// in the provision attempt.
		return nil, errors.Annotate(err, "run TLS Provision").Err()
	}

	opcli := longrunning.NewOperationsClient(conn)
	wReq := longrunning.WaitOperationRequest{
		Name: op.GetName(),
		Timeout: &duration.Duration{
			Seconds: 3600,
		},
	}

	// Wait for result
	//   for {
	//     if done() { return interpret(result) }
	//     timeout within deadline, leaving headroom for cancel.
	//     // this bit is confusing: WaitOperation takes both a Context and an explicit timeout.
	//     // Unclear what the returned errors are.
	//   }
	// If timeout,
	//   Cancel op
	//   return aborted/timed_out

	for {
		op, err = opcli.WaitOperation(ctx, &wReq)
		if err != nil {
			// Errors here indicate a failure in starting the operation, not failure
			// in the provision attempt.
			return nil, errors.Annotate(err, "run TLS Provision").Err()
		}
	}

	if errStatus := op.GetError(); errStatus != nil {
		panic(fmt.Sprintf("Operation error details: %v", errStatus.GetDetails()))
	}
	return nil, errors.Reason("Not implemented").Err()
}

const (
	osVersionKey         = "cros-version"
	gsImageArchivePrefix = "gs://chromeos-image-archive"
)

func gsPathToImage(labels map[string]string) (string, error) {
	for k, v := range labels {
		if k == osVersionKey {
			return fmt.Sprintf("%s/%s", gsImageArchivePrefix, v), nil
		}
	}
	return "", errors.Reason("failed to determine GS location for image").Err()
}
