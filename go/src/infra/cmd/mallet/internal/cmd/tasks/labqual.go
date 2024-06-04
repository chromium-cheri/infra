// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"regexp"
	"text/template"

	"github.com/maruel/subcommands"
	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	"infra/appengine/crosskylabadmin/api/fleet/v1"
	admnSite "infra/appengine/crosskylabadmin/site"
	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/libs/fleet/buildbucket"
)

const (
	firmwarePathTemplateString = "firmware-{{.Board}}-{{.MajorVersion}}-branch-firmware/{{.CrosVersion}}/{{.Board}}"
)

var (
	firmwarePathTemplate = template.Must(template.New("firmwarePath").Parse(firmwarePathTemplateString))
	releaseVersionRegex  = regexp.MustCompile("R[0-9]+-([0-9.]+)")
	boardRegex           = regexp.MustCompile("^(.+)-firmware/")
)

type inventoryServerEnv string

const (
	local   = "local"
	staging = "staging"
	prod    = "prod"
)

func (i *inventoryServerEnv) String() string {
	return string(*i)
}

func (i *inventoryServerEnv) Set(val string) error {
	switch val {
	case local, staging, prod:
		*i = inventoryServerEnv(val)
		return nil
	default:
		return fmt.Errorf("Invalid inventory server environment %q", val)
	}
}

var Labqual = &subcommands.Command{
	UsageLine: "labqual [FLAGS...] -board BOARD -pool POOL HOSTNAME [HOSTNAME...]",
	ShortDesc: "Run a lab qualification on given host(s) using the board's stable build",
	CommandRun: func() subcommands.CommandRun {
		c := &LabqualRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.pool, "pool", "", "Pool to schedule qualification jobs in (Required)")
		c.Flags.Var(&c.serverEnv, "env", "Inventory service environment to connect to (local, staging, prod)")
		return c
	},
}

type LabqualRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	pool      string
	serverEnv inventoryServerEnv
}

func (c *LabqualRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *LabqualRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {

	ctx := cli.GetContext(a, c, env)

	stdErrLog := log.New(a.GetErr(), "", 0)

	if c.pool == "" {
		return cmdlib.NewUsageError(c.Flags, "Flag '-pool' is required")
	}

	if len(args) == 0 {
		return cmdlib.NewUsageError(c.Flags, "Expected at least 1 hostname after flags")
	}

	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return fmt.Errorf("Failed to create HTTP client: %w", err)
	}

	var invServerUrl string
	prpcOptions := prpc.DefaultOptions()
	switch c.serverEnv.String() {
	case prod:
		invServerUrl = admnSite.ProdService
	case staging:
		invServerUrl = admnSite.StagingService
	case local:
		invServerUrl = admnSite.LocalService
		prpcOptions.Insecure = true
	default:
		invServerUrl = admnSite.ProdService
	}

	invClient := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    invServerUrl,
		Options: prpcOptions,
	})

	bbClient, err := buildbucket.NewBuildBucketClient(ctx, hc)
	if err != nil {
		return fmt.Errorf("Failed to create BuildBucket client: %w", err)
	}

	runErrs := []error{}

	for _, host := range args {

		stableReq := &fleet.GetStableVersionRequest{
			Hostname:                 host,
			SatlabInformationalQuery: false,
		}

		out, err := protojson.Marshal(stableReq)
		if err != nil {
			err = fmt.Errorf("Failed to marshal stable version request for host %q: %w", host, err)
			runErrs = append(runErrs, err)
			continue
		}

		stdErrLog.Printf("Stable version request: %s\n", out)

		stableResp, err := invClient.GetStableVersion(ctx, stableReq)
		if err != nil {
			err = fmt.Errorf("Failed to get stable version for host %q: %w", host, err)
			runErrs = append(runErrs, err)
			continue
		}

		stdErrLog.Printf("Response: %+v", stableResp)

		firmwareValues := struct {
			Board        string
			CrosVersion  string
			MajorVersion string
		}{
			CrosVersion: stableResp.CrosVersion,
		}

		subStrs := releaseVersionRegex.FindStringSubmatch(stableResp.CrosVersion)
		if len(subStrs) != 2 {
			err = fmt.Errorf("Failed to extract firmware version for host %q", host)
			runErrs = append(runErrs, err)
			continue
		}

		firmwareValues.MajorVersion = subStrs[1]

		subStrs = boardRegex.FindStringSubmatch(stableResp.FaftVersion)
		if len(subStrs) != 2 {
			err = fmt.Errorf("Failed to extract board for host %q", host)
			runErrs = append(runErrs, err)
			continue
		}

		board := subStrs[1]
		firmwareValues.Board = board

		stdErrLog.Printf("Firmware values: %+v", firmwareValues)

		b := bytes.Buffer{}
		err = firmwarePathTemplate.Execute(&b, firmwareValues)
		if err != nil {
			err = fmt.Errorf("Failed to create firmware path for host %q: %w", host, err)
			runErrs = append(runErrs, err)
			continue
		}
		firmwarePath := b.String()

		stdErrLog.Printf("Firmware path: %q", firmwarePath)

		var dims map[string]string

		dims = make(map[string]string)

		dims["dut_name"] = host

		cmd := buildbucket.Run{
			Board:       board,
			Pool:        c.pool,
			Image:       stableResp.FaftVersion,
			Priority:    50,
			TimeoutMins: 2330,
			CFT:         true,
			Harness:     "tauto",
			Tests:       []string{"tast.generic"},
			AddedDims:   dims,
			TestArgs:    fmt.Sprintf(`tast_expr='\(\"group:labqual_stable\"\) tast.firmware.firmwarePath=%s'`, firmwarePath),
			BBClient:    bbClient.BuildBucketClient,
		}

		url, err := cmd.TriggerRun(ctx)
		if err != nil {
			err = fmt.Errorf("Failed to start labqual on host %q: %w", host, err)
			runErrs = append(runErrs, err)
			continue
		}
		fmt.Fprintf(a.GetOut(), "Starting labqual on host %q: %s\n", host, url)
	}

	return errors.Join(runErrs...)
}
