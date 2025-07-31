// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands_test

import (
	"context"
	"testing"

	"go.chromium.org/chromiumos/config/go/test/api"
	dut_api "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"go.chromium.org/infra/cros/cmd/common_lib/interfaces"
	"go.chromium.org/infra/cros/cmd/cros_test_runner/data"
	"go.chromium.org/infra/cros/cmd/cros_test_runner/internal/commands"
)

type UnsupportedStateKeeper struct {
	interfaces.StateKeeper

	CrosTestRunnerRequest *api.CrosTestRunnerDynamicRequest
}

func TestBuildInputValidationCmdDeps_UnsupportedSK(t *testing.T) {
	t.Parallel()
	ftt.Run("Unsupported state keeper", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &UnsupportedStateKeeper{}
		cmd := commands.NewBuildInputValidationCmd()
		err := cmd.ExtractDependencies(ctx, sk)
		assert.Loosely(t, err, should.NotBeNil)
	})
}

func TestBuildInputValidationCmdDeps_MissingDeps(t *testing.T) {
	t.Parallel()
	ftt.Run("Cmd missing deps", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{CftTestRequest: nil}
		cmd := commands.NewBuildInputValidationCmd()
		err := cmd.ExtractDependencies(ctx, sk)
		assert.Loosely(t, err, should.NotBeNil)
	})
}

func TestBuildInputValidationCmdDeps_BadBuildMatch(t *testing.T) {
	t.Parallel()
	ftt.Run("Bad Build Match", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{
			ChromeOsBadBuilds: []map[string]string{
				{"build": "r140-16354.0.0", "board": "brya", "model": "kano"},   // No match
				{"build": "r140-16355.0.0", "board": "brya", "model": "kano"},   // Match
				{"build": "r140-16355.0.0", "board": "brya", "model": "redrix"}, // No Match
			},
			CrosTestRunnerRequest: &api.CrosTestRunnerDynamicRequest{
				Params: &api.CrosTestRunnerParams{
					PrimaryDut: &dut_api.DutModel{
						BuildTarget: "Brya", // match is case insensitive.
						ModelName:   "kaNo", // match is case insensitive.
					},
					Keyvals: map[string]string{
						"build": "brya-snapshot/R140-16355.0.0-111786-8708919740588105873",
					},
				},
			},
		}

		cmd := commands.NewBuildInputValidationCmd()
		cmd.ExtractDependencies(ctx, sk)

		err := cmd.Execute(ctx)
		assert.Loosely(t, err, should.NotBeNil)
	})
}

func TestBuildInputValidationCmdDeps_BadBuild_NoMatch_DifferentBuild(t *testing.T) {
	t.Parallel()
	ftt.Run("Bad Build No Match On Build Id", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{
			ChromeOsBadBuilds: []map[string]string{
				{"build": "R140-16355.0.0", "board": "brya", "model": "kano"},
			},
			CrosTestRunnerRequest: &api.CrosTestRunnerDynamicRequest{
				Params: &api.CrosTestRunnerParams{
					PrimaryDut: &dut_api.DutModel{
						BuildTarget: "brya",
						ModelName:   "kano",
					},
					Keyvals: map[string]string{
						"build": "brya-snapshot/R140-16356.0.0-111786-8708919740588105873",
					},
				},
			},
		}

		cmd := commands.NewBuildInputValidationCmd()
		cmd.ExtractDependencies(ctx, sk)

		err := cmd.Execute(ctx)
		assert.Loosely(t, err, should.BeNil)
	})
}

func TestBuildInputValidationCmdDeps_BadBuild_NoMatch_DifferentDutModel(t *testing.T) {
	t.Parallel()
	ftt.Run("Bad Build Match on build id but not DUT model", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{
			ChromeOsBadBuilds: []map[string]string{
				{"build": "R140-16355.0.0", "board": "brya", "model": "kano"},
			},
			CrosTestRunnerRequest: &api.CrosTestRunnerDynamicRequest{
				Params: &api.CrosTestRunnerParams{
					PrimaryDut: &dut_api.DutModel{
						BuildTarget: "brya",
						ModelName:   "redrix",
					},
					Keyvals: map[string]string{
						"build": "brya-snapshot/R140-16355.0.0-111786-8708919740588105873",
					},
				},
			},
		}

		cmd := commands.NewBuildInputValidationCmd()
		cmd.ExtractDependencies(ctx, sk)

		err := cmd.Execute(ctx)
		assert.Loosely(t, err, should.BeNil)
	})
}

func TestBuildInputValidationCmdDeps_BadBuild_NoMatch_DifferentDutBoard(t *testing.T) {
	t.Parallel()
	ftt.Run("Bad Build Match on build id but not DUT board", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{
			ChromeOsBadBuilds: []map[string]string{
				{"build": "R140-16355.0.0", "board": "nissa", "model": "kano"}, // Likely not even possible, but different board same model should fail to match as well.
			},
			CrosTestRunnerRequest: &api.CrosTestRunnerDynamicRequest{
				Params: &api.CrosTestRunnerParams{
					PrimaryDut: &dut_api.DutModel{
						BuildTarget: "brya",
						ModelName:   "redrix",
					},
					Keyvals: map[string]string{
						"build": "brya-snapshot/R140-16355.0.0-111786-8708919740588105873",
					},
				},
			},
		}

		cmd := commands.NewBuildInputValidationCmd()
		cmd.ExtractDependencies(ctx, sk)

		err := cmd.Execute(ctx)
		assert.Loosely(t, err, should.BeNil)
	})
}

func TestBuildInputValidationCmdDeps_MissingBuild(t *testing.T) {
	t.Parallel()
	ftt.Run("Cmd missing build dependency", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{
			CrosTestRunnerRequest: &api.CrosTestRunnerDynamicRequest{
				Params: &api.CrosTestRunnerParams{
					PrimaryDut: &dut_api.DutModel{
						BuildTarget: "brya",
						ModelName:   "kano",
					},
					Keyvals: map[string]string{},
				},
			},
		}
		cmd := commands.NewBuildInputValidationCmd()
		err := cmd.ExtractDependencies(ctx, sk)
		assert.Loosely(t, err, should.NotBeNil)
	})
}

func TestBuildInputValidationCmdDeps_UpdateSK(t *testing.T) {
	t.Parallel()
	ftt.Run("Cmd with no updates", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{CftTestRequest: nil}
		cmd := commands.NewBuildInputValidationCmd()
		err := cmd.UpdateStateKeeper(ctx, sk)
		assert.Loosely(t, err, should.BeNil)
	})
}

func TestBuildInputValidationCmdDeps_Execute(t *testing.T) {
	t.Parallel()
	ftt.Run("BuildInputValidationCmd execute", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{
			CftTestRequest: &skylab_test_runner.CFTTestRequest{ParentBuildId: 12345678},
		}
		cmd := commands.NewBuildInputValidationCmd()

		// Extract deps first
		err := cmd.ExtractDependencies(ctx, sk)
		assert.Loosely(t, err, should.BeNil)

		// Execute cmd
		err = cmd.Execute(ctx)
		assert.Loosely(t, err, should.BeNil)

		// Update SK
		err = cmd.UpdateStateKeeper(ctx, sk)
		assert.Loosely(t, err, should.BeNil)
	})
}
