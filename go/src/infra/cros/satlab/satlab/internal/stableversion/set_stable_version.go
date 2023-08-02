// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stableversion

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/googleapis/gax-go/v2"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"

	"infra/cmd/shivas/utils"
	"infra/cros/satlab/satlab/internal/components/ufs"
	"infra/cros/satlab/satlab/internal/pkg/google.golang.org/google/chromeos/moblab"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmdsupport/cmdlib"
	"infra/cros/satlab/satlab/internal/site"
	ufsApi "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"

	moblabpb "google.golang.org/genproto/googleapis/chromeos/moblab/v1beta1"
)

// If allowSetModelBoard is true, then the user is allowed to create new entries for a host&model.
// If allowSetModelBoard is false, then the user is blocked from creating new entries a host&model.
//
// We set this variable to false. We want to force users to use the per-host override so that it is
// easier to replace the stable version implementation with a new service behind the scenes without
// a change in user-facing behavior.
const allowSetModelBoard = false

var SetStableVersionCmd = &subcommands.Command{
	UsageLine: `set-stable-version`,
	ShortDesc: `Set the stable version using {board, model} or {hostname}.`,
	CommandRun: func() subcommands.CommandRun {
		r := &setStableVersionRun{}

		r.authFlags.Register(&r.Flags, site.DefaultAuthOptions)
		r.envFlags.Register(&r.Flags)
		r.commonFlags.Register(&r.Flags)

		// if allowSetModelBoard (
		fmt.Println("WARNING: internal users must use hostname override instead of board/model")
		r.Flags.StringVar(&r.board, "board", "", `the board or build target (used with model)`)
		r.Flags.StringVar(&r.model, "model", "", `the model (used with board)`)
		// )

		r.Flags.StringVar(&r.hostname, "hostname", "", `the hostname (used by itself)`)
		r.Flags.StringVar(&r.os, "os", "", `the OS version to set (no change if empty)`)
		r.Flags.StringVar(&r.fw, "fw", "", `the firmware version to set (no change if empty)`)
		r.Flags.StringVar(&r.fwImage, "fwImage", "", `the firmware image version to set (no change if empty)`)
		return r
	},
}

// SetStableVersionRun is the command for adminclient set-stable-version.
type setStableVersionRun struct {
	subcommands.CommandRunBase

	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	board    string
	model    string
	hostname string
	os       string
	fw       string
	fwImage  string
}

// Run runs the command, prints the error if there is one, and returns an exit status.
func (c *setStableVersionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// ProduceRequest creates a request that can be used as a key to set the stable version.
// If the command line arguments do not unambiguously indicate how to create such a request, we fail.
func (c *setStableVersionRun) produceRequest(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) (*fleet.SetSatlabStableVersionRequest, error) {
	req := &fleet.SetSatlabStableVersionRequest{}
	useHostnameStrategy := c.hostname != ""
	useBoardModelStrategy := allowSetModelBoard && (c.board != "") && (c.model != "")

	// Validate and populate the strategy field of the request.
	if err := func() error {
		if useHostnameStrategy {
			if useBoardModelStrategy {
				return errors.Reason("board and model should not be set if hostname is provided").Err()
			}
			req.Strategy = &fleet.SetSatlabStableVersionRequest_SatlabHostnameStrategy{
				SatlabHostnameStrategy: &fleet.SatlabHostnameStrategy{
					Hostname: c.hostname,
				},
			}
			return nil
		} // Hostname strategy not set.
		if !useBoardModelStrategy {
			return errors.Reason("must provide hostname").Err()
		}
		req.Strategy = &fleet.SetSatlabStableVersionRequest_SatlabBoardAndModelStrategy{
			SatlabBoardAndModelStrategy: &fleet.SatlabBoardAndModelStrategy{
				Board: c.board,
				Model: c.model,
			},
		}
		return nil
	}(); err != nil {
		return nil, err
	}

	// TODO(gregorynisbet): Consider adding validation here instead of on the server side
	req.CrosVersion = c.os
	req.FirmwareVersion = c.fw
	req.FirmwareImage = c.fwImage

	return req, nil
}

// InnerRun creates a client, sends a GetStableVersion request, and prints the response.
func (c *setStableVersionRun) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	ctx = utils.SetupContext(ctx, c.envFlags.GetNamespace())

	useBoardModel := c.board != "" && c.model != ""
	newHostname, err := preprocessHostname(c.commonFlags, c.hostname, nil, nil, useBoardModel)
	if err != nil {
		return errors.Annotate(err, "set stable version").Err()
	}
	c.hostname = newHostname

	req, err := c.produceRequest(ctx, a, args, env)
	if err != nil {
		return errors.Annotate(err, "set stable version").Err()
	}

	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "set stable version").Err()
	}

	invWithSVClient := fleet.NewInventoryPRPCClient(
		&prpc.Client{
			C:       hc,
			Host:    c.envFlags.GetCrosAdmService(),
			Options: site.DefaultPRPCOptions,
		},
	)

	resp, err := invWithSVClient.SetSatlabStableVersion(ctx, req)

	// Skip error handling for cros-inventory call for external partners that receive ACL-related error
	if err != nil {
		if status.Code(err) != codes.PermissionDenied && !useBoardModel {
			if err != nil {
				return errors.Annotate(err, "get stable version").Err()
			}
			out, err := protojson.MarshalOptions{
				Indent: "  ",
			}.Marshal(resp)
			if err != nil {
				return errors.Annotate(err, "get stable version").Err()
			}
			fmt.Fprintf(a.GetOut(), "%s\n", out)
		}
	}

	// if either board or model are not provided, use hostname to fetch them via UFS
	if !useBoardModel {
		if c.hostname == "" {
			return errors.Reason("Must specify either hostname OR board/model").Err()
		}
		ufs, err := ufs.NewUFSClient(ctx, c.envFlags.GetUFSService(), &c.authFlags)
		if err != nil {
			cmdlib.PrintError(a, errors.Reason("Error connecting to UFS: %s", err).Err())
			return err
		}

		ufsMetadata, err := fetchMetadataFromUFS(ctx, ufs, c.hostname)
		if c.commonFlags.Verbose {
			fmt.Printf("Fetched metadata from UFS, recieved %+v", ufsMetadata)
		}
		if err != nil {
			return errors.Reason("Failed to fetch metadata from UFS: %v", err).Err()
		}
		c.board = ufsMetadata.board
		c.model = ufsMetadata.model
	}

	recovery_version := &RecoveryVersion{
		Board:   c.board,
		Model:   c.model,
		Os:      c.os,
		Fw:      c.fw,
		FwImage: c.fwImage,
	}

	// If OS, FW or FW Image not provided, fetch an arbitrary stable version and save locally
	if c.os == "" || c.fw == "" || c.fwImage == "" {
		moblabClient, err := moblab.NewBuildClient(ctx, option.WithCredentialsFile(site.GetServiceAccountPath()))
		if err != nil {
			return errors.Annotate(err, "satlab new moblab api build client").Err()
		}
		recovery_version, err = FindMostStableBuild(ctx, moblabClient, c.board, c.model)
		if err != nil {
			return errors.Annotate(err, "find most stable build").Err()
		}
	}
	err = WriteLocalStableVersion(recovery_version, "/config/recovery_versions/")
	if err != nil {
		return errors.Annotate(err, "write local stable version").Err()
	}
	return nil
}

// Save recovery version to specified directory
func WriteLocalStableVersion(recovery_version *RecoveryVersion, path string) error {

	// Create recovery_versions directory if not yet created
	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		return errors.Annotate(err, "mkdir recovery version").Err()
	}

	fname := path + recovery_version.Board + "-" + recovery_version.Model + ".json"
	file, err := json.MarshalIndent(recovery_version, "", " ")
	if err != nil {
		return errors.Annotate(err, "marshal recovery version").Err()
	}

	f, err := os.Create(fname)
	if err != nil {
		return err
	}
	_, err = f.Write(file)
	if err != nil {
		f.Close()
		return err
	}
	fmt.Println("Recovery Version written locally: ", string(file))
	err = f.Close()
	if err != nil {
		return err
	}

	return nil
}

// fetchMetadataFromUFS pulls information about the asset and DUT of a given host
func fetchMetadataFromUFS(ctx context.Context, ufsClient ufs.UFSClient, host string) (ufsMetadata, error) {

	dut, err := ufsClient.GetMachineLSE(ctx, &ufsApi.GetMachineLSERequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, host),
	})
	if err != nil {
		return ufsMetadata{}, errors.Reason("Error fetching DUT %s from UFS: %s", host, err).Err()
	}
	if len(dut.GetMachines()) == 0 {
		return ufsMetadata{}, errors.Reason("Fetched DUT %s has no machineId", host).Err()
	}

	machineId := dut.GetMachines()[0]
	machine, err := ufsClient.GetMachine(ctx, &ufsApi.GetMachineRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineCollection, machineId),
	})
	if err != nil {
		return ufsMetadata{}, errors.Reason("Error fetching machine %s from UFS: %s", host, err).Err()
	}

	model := machine.GetChromeosMachine().GetModel()
	board := machine.GetChromeosMachine().GetBuildTarget()

	return ufsMetadata{board: board, model: model}, nil
}

// Fetch a stable recovery version for a given board model
func FindMostStableBuild(ctx context.Context, moblabClient MoblabClient, board string, model string) (*RecoveryVersion, error) {

	// fetch os image and fw
	findBuildRequest := &moblabpb.FindMostStableBuildRequest{
		BuildTarget: "buildTargets/" + board,
	}
	resp, err := moblabClient.FindMostStableBuild(ctx, findBuildRequest)
	if err != nil {
		return nil, err
	}
	milestone := strings.Split(resp.GetBuild().GetMilestone(), "/")[1]
	os := "R" + milestone + "-" + resp.Build.GetBuildVersion()
	fw := resp.Build.GetRwFirmwareVersion()

	listMilestonesRequest := &moblabpb.ListBuildsRequest{
		Parent: fmt.Sprintf("buildTargets/%s/models/%s", board, model),
		Filter: "type=firmware",
	}
	listMilestonesResponse := moblabClient.ListBuilds(ctx, listMilestonesRequest)
	milestoneBuild, err := listMilestonesResponse.Next()
	if err != nil {
		return nil, err
	}
	fw_milestone := strings.Split(milestoneBuild.GetMilestone(), "/")[1]

	// fetch firmware build version
	listBuildVersionsRequest := &moblabpb.ListBuildsRequest{
		Parent:   fmt.Sprintf("buildTargets/%s/models/%s", board, model),
		Filter:   fmt.Sprintf("type=firmware+milestone=milestones/%s", fw_milestone),
		PageSize: 1,
	}
	listBuildVersionsResponse := moblabClient.ListBuilds(ctx, listBuildVersionsRequest)
	firmwareBuild, err := listBuildVersionsResponse.Next()
	if err != nil {
		return nil, err
	}
	fwImage := fmt.Sprintf("%s-firmware/R%s-%s", board, fw_milestone, firmwareBuild.GetBuildVersion())

	rv := &RecoveryVersion{
		Board:   board,
		Model:   model,
		Os:      os,
		Fw:      fw,
		FwImage: fwImage,
	}
	return rv, nil
}

// ufsMetadata is bag of data for fields we want to extract from UFS
type ufsMetadata struct {
	board string
	model string
}

// MoblabClient interface provides subset of Moblab API methods relevant to Stable Version functionality
type MoblabClient interface {
	FindMostStableBuild(ctx context.Context, req *moblabpb.FindMostStableBuildRequest, opts ...gax.CallOption) (*moblabpb.FindMostStableBuildResponse, error)
	ListBuilds(ctx context.Context, req *moblabpb.ListBuildsRequest, opts ...gax.CallOption) *moblab.BuildIterator
}

type RecoveryVersion struct {
	Board   string
	Model   string
	Os      string
	Fw      string
	FwImage string
}
