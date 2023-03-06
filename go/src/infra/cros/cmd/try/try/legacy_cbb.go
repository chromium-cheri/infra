// Copyright 2023 The ChromiumOS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// TODO(b/250023328): Delete this file when CBB SDK builder is deleted.

package try

import (
	"context"
	gerr "errors"
	"fmt"
	"log"
	"os"
	"strings"

	bb "infra/cros/internal/buildbucket"
	"infra/cros/internal/cmd"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"
)

const (
	legacyCBBBuilderFullName = "chromeos/general/Try"
)

func GetCmdLegacyCBB() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "legacy-cbb [flags]",
		ShortDesc: "Run a legacy CBB builder.",
		CommandRun: func() subcommands.CommandRun {
			c := &legacyCBBRun{}
			c.cmdRunner = cmd.RealCommandRunner{}
			c.addDryrunFlag()
			c.addPatchesFlag()
			c.Flags.StringVar(&c.cbbConfig, "cbb-config", "", "Name of cbb_config, e.g. 'chromiumos-sdk-tryjob'")
			return c
		},
	}
}

// legacyCBBRun tracks relevant info for a given `try legacy-cbb` run.
type legacyCBBRun struct {
	tryRunBase
	propsFile *os.File
	cbbConfig string
}

// Run provides the logic for a `try legacy-cbb` command run.
func (l *legacyCBBRun) Run(_ subcommands.Application, _ []string, _ subcommands.Env) int {
	l.stdoutLog = log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)
	l.stderrLog = log.New(os.Stderr, "", log.LstdFlags|log.Lmicroseconds)

	ctx := context.Background()
	// Need to call run first to do LUCI auth / set up other shared constructs.
	if ret, err := l.run(ctx); err != nil {
		l.LogErr(err.Error())
		return ret
	}
	if err := l.validate(ctx); err != nil {
		l.LogErr(err.Error())
		return CmdError
	}

	propsStruct, err := l.bbClient.GetBuilderInputProps(ctx, legacyCBBBuilderFullName)
	if err != nil {
		l.LogErr(err.Error())
		return CmdError
	}

	// Set properties particular to CBB builds.
	if err := bb.SetProperty(propsStruct, "cbb_branch", "main"); err != nil {
		l.LogErr(err.Error())
		return CmdError
	}

	if err := bb.SetProperty(propsStruct, "cbb_config", l.cbbConfig); err != nil {
		l.LogErr(err.Error())
		return CmdError
	}

	if err := bb.SetProperty(propsStruct, "cbb_display_label", "tryjob"); err != nil {
		l.LogErr(err.Error())
		return CmdError
	}

	// Tag with cbb_email for tracking with go/cros-ci-builds- (Tryjobs).
	stdout, _, err := l.RunCmd(ctx, "led", "auth-info")
	if err != nil {
		l.LogErr(err.Error())
		return CmdError
	}
	email, err := parseEmailFromAuthInfo(stdout)
	if err != nil {
		l.LogErr(err.Error())
		return CmdError
	}
	if err := bb.SetProperty(propsStruct, "cbb_email", email); err != nil {
		l.LogErr(err.Error())
		return CmdError
	}

	// Set patches in the way CBB builds expect.
	if len(l.patches) > 0 {
		var cbb_extra_args []string
		cbb_extra_args = append(cbb_extra_args, "--remote-trybot", "-b", "main")

		for _, p := range l.patches {
			// CBB expects only the patch number, which appears after the last /.
			pNum := p[strings.LastIndex(p, "/")+1:]
			cbb_extra_args = append(cbb_extra_args, "-g", pNum)
		}

		if err := bb.SetProperty(propsStruct, "cbb_extra_args", cbb_extra_args); err != nil {
			l.LogErr(err.Error())
			return CmdError
		}
	}

	var propsFile *os.File
	if l.propsFile != nil {
		propsFile = l.propsFile
	} else {
		propsFile, err = os.CreateTemp("", "input_props")
		if err != nil {
			l.LogErr(err.Error())
			return CmdError
		}
	}
	if err := bb.WriteStructToFile(propsStruct, propsFile); err != nil {
		l.LogErr(errors.Annotate(err, "writing input properties to tempfile").Err().Error())
		return UnspecifiedError
	}
	if l.propsFile == nil {
		defer os.Remove(propsFile.Name())
	}
	l.bbAddArgs = append(l.bbAddArgs, "-p", fmt.Sprintf("@%s", propsFile.Name()))

	if err := l.runLegacyCBBBuilder(ctx); err != nil {
		l.LogErr(err.Error())
		return CmdError
	}
	return Success
}

// Validates args for the command.
func (l *legacyCBBRun) validate(ctx context.Context) error {
	if err := l.tryRunBase.validate(); err != nil {
		return err
	}
	if l.cbbConfig == "" {
		return gerr.New("--cbb-config is required")
	}
	return nil
}

// runLegacyCBBBuilder creates a legacy CBB build via `bb add`, and reports it to the user.
func (l *legacyCBBRun) runLegacyCBBBuilder(ctx context.Context) error {
	l.bbAddArgs = append(l.bbAddArgs, "-t", "cbb_branch:main")
	l.bbAddArgs = append(l.bbAddArgs, "-t", fmt.Sprintf("cbb_config:%s", l.cbbConfig))
	l.bbAddArgs = append(l.bbAddArgs, "-t", "cbb_display_label:tryjob")

	_, err := l.bbClient.BBAdd(ctx, l.dryrun, append([]string{legacyCBBBuilderFullName}, l.bbAddArgs...)...)
	return err
}
