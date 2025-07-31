// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogo/protobuf/jsonpb"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/common_lib/interfaces"
	"go.chromium.org/infra/cros/cmd/cros_test_runner/data"
)

// BuildInputValidationCmd represents build input validation command.
type BuildInputValidationCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	// Deps
	CftTestRequest        *skylab_test_runner.CFTTestRequest
	CrosTestRunnerRequest *api.CrosTestRunnerDynamicRequest
	ChromeOsBadBuilds     []map[string]string
	Board                 string
	Model                 string
	Build                 string
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *BuildInputValidationCmd) ExtractDependencies(ctx context.Context, ski interfaces.StateKeeperInterface) error {
	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, sk)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// Execute executes the command by wrapping unwrappedExecute with a custom error
// message.
func (cmd *BuildInputValidationCmd) Execute(ctx context.Context) error {
	err := cmd.unwrappedExecute(ctx)
	if err != nil {
		return &common.TestRunnerError{
			Type: skylab_test_runner.TestRunnerErrorType_INPUT_VALIDATION,
			Err:  err,
		}
	}
	return nil
}

// unwrappedExecute executes the command and returns a regular error.
func (cmd *BuildInputValidationCmd) unwrappedExecute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Inputs validation")
	defer func() { step.End(err) }()

	if cmd.CrosTestRunnerRequest != nil {
		if cmd.CrosTestRunnerRequest.GetBuild().GetParentBuildId() != 0 {
			step.SetSummaryMarkdown(fmt.Sprintf("* [parent CTP](https://cr-buildbucket.appspot.com/build/%d)", cmd.CrosTestRunnerRequest.GetBuild().GetParentBuildId()))
		}

		if cmd.CftTestRequest != nil && cmd.CftTestRequest.GetTranslateTrv2Request() {
			cftReq := step.Log("CftTestRequest")
			marsh := jsonpb.Marshaler{Indent: "  "}
			if err = marsh.Marshal(cftReq, cmd.CftTestRequest); err != nil {
				err = errors.Annotate(err, "failed to marshal proto").Err()
				return err
			}
			translatedReq := step.Log("Translated CrosTestRunnerRequest")
			if err = marsh.Marshal(translatedReq, cmd.CrosTestRunnerRequest); err != nil {
				err = errors.Annotate(err, "failed to marshal proto").Err()
				return err
			}
		} else {
			req := step.Log("request")
			marsh := jsonpb.Marshaler{Indent: "  "}
			if err = marsh.Marshal(req, cmd.CrosTestRunnerRequest); err != nil {
				err = errors.Annotate(err, "failed to marshal proto").Err()
			}
		}

		// Validate the build
		err = cmd.validateBuild(ctx)

		return err
	}

	req := step.Log("request")
	marsh := jsonpb.Marshaler{Indent: "  "}
	if err = marsh.Marshal(req, cmd.CftTestRequest); err != nil {
		err = errors.Annotate(err, "failed to marshal proto").Err()
	}

	return err
}

func (cmd *BuildInputValidationCmd) extractDepsFromHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if sk.CrosTestRunnerRequest == nil {
		logging.Infof(ctx, "Warning: cmd %q missing dependency: CrosTestRunnerRequest")
		if sk.CftTestRequest == nil {
			return fmt.Errorf("Cmd %q missing dependency: CftTestRequest", cmd.GetCommandType())
		}
		cmd.CftTestRequest = sk.CftTestRequest
	} else {
		cmd.CrosTestRunnerRequest = sk.CrosTestRunnerRequest
		// Translation path.
		if sk.CftTestRequest != nil && sk.CftTestRequest.GetTranslateTrv2Request() {
			cmd.CftTestRequest = sk.CftTestRequest
		}

		// Parse info relevant to determining whether this request is being made for an invalid build/model/target combination.
		cmd.ChromeOsBadBuilds = sk.ChromeOsBadBuilds

		// Populate Board/Model/Build, assuming sufficient information in the request
		if build, ok := sk.CrosTestRunnerRequest.Params.Keyvals["build"]; ok {
			cmd.Build = build
		} else {
			return fmt.Errorf("Cmd %q missing dependency: build", cmd.GetCommandType())
		}
		if sk.CrosTestRunnerRequest.GetParams().GetPrimaryDut() != nil {
			cmd.Board = sk.CrosTestRunnerRequest.Params.PrimaryDut.GetBuildTarget()
			cmd.Model = sk.CrosTestRunnerRequest.Params.PrimaryDut.GetModelName()
		}
	}

	return nil
}

func (cmd *BuildInputValidationCmd) validateBuild(ctx context.Context) error {
	if cmd.Build == "" {
		// Cannot check for bad builds if we don't know the current build.
		logging.Infof(ctx, "Build version not available, skipping bad build check. Cmd: %v", cmd)
		return nil
	}
	logging.Infof(ctx, "Checking for bad builds, current build: %s, board: %s, model: %s, badBuilds: %v", cmd.Build, cmd.Board, cmd.Model, cmd.ChromeOsBadBuilds)
	for _, badBuild := range cmd.ChromeOsBadBuilds {
		if !strings.Contains(strings.ToLower(cmd.Build), strings.ToLower(badBuild["build"])) {
			continue
		}

		boardMatch := badBuild["board"] == "" || strings.EqualFold(badBuild["board"], cmd.Board)
		modelMatch := badBuild["model"] == "" || strings.EqualFold(badBuild["model"], cmd.Model)

		if boardMatch && modelMatch {
			return fmt.Errorf("build %s is listed as a bad build for board %q and model %q", cmd.Build, cmd.Board, cmd.Model)
		}
	}
	return nil
}

func NewBuildInputValidationCmd() *BuildInputValidationCmd {
	abstractCmd := interfaces.NewAbstractCmd(BuildInputValidationCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &BuildInputValidationCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}
