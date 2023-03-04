// Copyright 2023 The ChromiumOS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// TODO(b/250023328): Delete this file when CBB SDK builder is deleted.

package try

import (
	"context"
	"fmt"
	"os"
	"testing"

	"infra/cros/internal/assert"
	bb "infra/cros/internal/buildbucket"
	"infra/cros/internal/cmd"
)

func TestValidate_legacyCBBRun(t *testing.T) {
	t.Parallel()
	const (
		legacyCBBBuilder = "chromeos/general/Try"
	)
	ctx := context.Background()

	// Test the good workflow
	cmdRunner := &cmd.FakeCommandRunner{
		ExpectedCmd: []string{"bb", "builders", "chromeos/general"},
		Stdout:      legacyCBBBuilder,
	}
	l := legacyCBBRun{
		tryRunBase: tryRunBase{
			cmdRunner: cmdRunner,
			bbClient:  bb.NewClient(cmdRunner, nil, nil),
		},
		cbbConfig: "non-empty",
	}
	assert.NilError(t, l.validate(ctx))

	// Patch set provided
	l.tryRunBase.patches = []string{"crrev.com/c/1234567"}
	assert.NilError(t, l.validate(ctx))

	// No CBB config
	l.cbbConfig = ""
	assert.NonNilError(t, l.validate(ctx))

}

type legacyCBBTestConfig struct {
	// e.g. ["crrev.com/c/1234567"]
	patches []string
	// e.g. chromiumos-sdk-tryjob
	cbbConfig string
	// e.g. Try
	expectedBuilder string
	// e.g. chromeos/general
	expectedBucket string
	dryrun         bool
}

func doLegacyCBBTest(t *testing.T, tc *legacyCBBTestConfig) {
	t.Helper()
	propsFile, err := os.CreateTemp("", "input_props")
	defer os.Remove(propsFile.Name())
	assert.NilError(t, err)

	expectedBuilder := tc.expectedBuilder
	expectedBucket := tc.expectedBucket

	l := &cmd.FakeCommandRunnerMulti{
		CommandRunners: []cmd.FakeCommandRunner{
			bb.FakeAuthInfoRunner("bb", 0),
			bb.FakeAuthInfoRunner("led", 0),
			{
				ExpectedCmd: []string{
					"led", "auth-info",
				},
				Stdout: "Logged in as sundar@google.com.\n\nOAuth token details:\n...",
			},
		},
	}
	l.CommandRunners = append(l.CommandRunners,
		cmd.FakeCommandRunner{
			ExpectedCmd: []string{
				"led",
				"get-builder",
				fmt.Sprintf("%s:%s", expectedBucket, expectedBuilder),
			},
			Stdout: validJSON,
		})
	l.CommandRunners = append(l.CommandRunners,
		cmd.FakeCommandRunner{
			ExpectedCmd: []string{
				"led",
				"auth-info",
			},
			Stdout: "Logged in as sundar@google.com.\n\nfoo...",
		})
	expectedAddCmd := []string{"bb", "add", fmt.Sprintf("%s/%s", expectedBucket, expectedBuilder)}
	expectedAddCmd = append(expectedAddCmd, "-t", "tryjob-launcher:sundar@google.com")
	for _, patch := range tc.patches {
		expectedAddCmd = append(expectedAddCmd, "-cl", patch)
	}
	expectedAddCmd = append(expectedAddCmd, "-p", fmt.Sprintf("@%s", propsFile.Name()))
	expectedAddCmd = append(expectedAddCmd, "-t", "cbb_branch:main")
	expectedAddCmd = append(expectedAddCmd, "-t", fmt.Sprintf("cbb_config:%s", tc.cbbConfig))

	expectedAddCmd = append(expectedAddCmd, "-t", "cbb_display_label:tryjob")
	expectedAddCmd = append(expectedAddCmd, "-t", "cbb_email:sundar@google.com")
	if !tc.dryrun {
		l.CommandRunners = append(l.CommandRunners,
			cmd.FakeCommandRunner{
				ExpectedCmd: expectedAddCmd,
				Stdout:      bbAddOutput("12345"),
			},
		)
	}

	r := legacyCBBRun{
		tryRunBase: tryRunBase{
			cmdRunner:            l,
			patches:              tc.patches,
			dryrun:               tc.dryrun,
			skipProductionPrompt: true,
		},
		propsFile: propsFile,
		cbbConfig: tc.cbbConfig,
	}
	ret := r.Run(nil, nil, nil)
	assert.IntsEqual(t, ret, Success)

	properties, err := bb.ReadStructFromFile(propsFile.Name())
	assert.NilError(t, err)

	cbbConfigProp := properties.GetFields()["cbb_config"].GetStringValue()
	assert.StringsEqual(t, tc.cbbConfig, cbbConfigProp)
}

func TestLegacyCBB_production(t *testing.T) {
	t.Parallel()
	doLegacyCBBTest(t, &legacyCBBTestConfig{
		expectedBuilder: "Try",
		expectedBucket:  "chromeos/general",
		cbbConfig:       "chromiumos-sdk-tryjob",
	})
}

func TestLegacyCBB_dryrun(t *testing.T) {
	t.Parallel()
	doLegacyCBBTest(t, &legacyCBBTestConfig{
		expectedBuilder: "Try",
		expectedBucket:  "chromeos/general",
		cbbConfig:       "chromiumos-sdk-tryjob",
		dryrun:          true,
	})
}
