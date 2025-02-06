// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands_test

import (
	"context"
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"infra/cros/cmd/common_lib/commonexecutors"
	"infra/cros/cmd/common_lib/tools/crostoolrunner"
	"infra/cros/cmd/cros_test_runner/data"
	"infra/cros/cmd/cros_test_runner/internal/commands"
	vmlabapi "infra/libs/vmlab/api"
)

func buildDutVMGetImageCmdForTest() *commands.DutVMGetImageCmd {
	ctrCipd := crostoolrunner.CtrCipdInfo{Version: "prod"}
	ctr := &crostoolrunner.CrosToolRunner{CtrCipdInfo: ctrCipd}
	exec := commonexecutors.NewCtrExecutor(ctr)
	cmd := commands.NewDutVMGetImageCmd(exec)
	return cmd
}

func TestDutVMGetImageCmd_MissingDeps(t *testing.T) {
	t.Parallel()
	ftt.Run("Cmd missing deps", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{}
		cmd := buildDutVMGetImageCmdForTest()
		err := cmd.ExtractDependencies(ctx, sk)
		assert.Loosely(t, err, should.NotBeNil)
	})
}

func TestDutVMGetImageCmd_MissingDepsBuild(t *testing.T) {
	t.Parallel()
	ftt.Run("Cmd missing deps name", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{CftTestRequest: &skylab_test_runner.CFTTestRequest{}}
		cmd := buildDutVMGetImageCmdForTest()
		err := cmd.ExtractDependencies(ctx, sk)
		assert.Loosely(t, err, should.NotBeNil)
	})
}

func TestDutVMGetImageCmd_ExtractDepsSuccess(t *testing.T) {
	t.Parallel()
	ftt.Run("Cmd extract deps success", t, func(t *ftt.Test) {
		ctx := context.Background()
		keyVals := make(map[string]string, 0)
		keyVals["build"] = "betty/R101"
		sk := &data.HwTestStateKeeper{CftTestRequest: &skylab_test_runner.CFTTestRequest{
			AutotestKeyvals: keyVals,
		}}
		cmd := buildDutVMGetImageCmdForTest()
		err := cmd.ExtractDependencies(ctx, sk)
		assert.Loosely(t, err, should.BeNil)
		assert.Loosely(t, cmd.DutVMGceImage, should.Equal(sk.DutVMGceImage))
	})
}

func TestDutVMGetImageCmd_UpdateSK(t *testing.T) {
	t.Parallel()
	ftt.Run("Cmd update SK", t, func(t *ftt.Test) {
		ctx := context.Background()
		sk := &data.HwTestStateKeeper{
			DutVM: nil,
		}
		cmd := buildDutVMGetImageCmdForTest()
		cmd.DutVMGceImage = &vmlabapi.GceImage{
			Name:    "some-name",
			Project: "some-project",
		}

		err := cmd.UpdateStateKeeper(ctx, sk)
		assert.Loosely(t, err, should.BeNil)
		assert.Loosely(t, sk.DutVMGceImage, should.Equal(cmd.DutVMGceImage))
	})
}
