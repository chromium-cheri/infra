// Copyright 2022 The ChromiumOS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"

	"infra/cros/internal/cmd"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"
)

// tryRunBase contains data for a single `try` command run.
type tryRunBase struct {
	subcommands.CommandRunBase
	gitCookiesPath string
	branch         string
	staging        bool
	// Patches of the form of "crrev.com/c/1234567", "crrev.com/i/1234567".
	patchStr  string
	patches   []string
	cmdRunner cmd.CommandRunner
	// Map of hosts to gerrit clients.
}

// addBranchFlag creates a `-branch` command-line flag to specify the branch.
func (m *tryRunBase) addBranchFlag() {
	m.Flags.StringVar(&m.branch, "branch", "main", "Specify the branch on which to run the builder.")
}

// addStagingFlag creates a `-staging` command-line flag for a try subcommand.
func (m *tryRunBase) addStagingFlag() {
	m.Flags.BoolVar(&m.staging, "staging", false, "Run a staging builder instead of a prod builder.")
}

// addStagingFlag creates a `-staging` command-line flag for a try subcommand.
func (m *tryRunBase) addPatchesFlag() {
	m.Flags.StringVar(&m.patchStr, "patches", "", "(comma-separated) patches to apply to the build, e.g. crrev.com/c/1234567,crrev.com/i/1234567.")
}

func (m *tryRunBase) validate(ctx context.Context) error {
	if strings.TrimSpace(m.patchStr) != "" {
		m.patches = strings.Split(m.patchStr, ",")

		patchSpec := regexp.MustCompile(`^crrev\.com\/(?P<host>[ci])\/(?P<number>\d{7})$`)
		for _, patch := range m.patches {
			if !patchSpec.MatchString(patch) {
				return fmt.Errorf("invalid patch \"%s\"", patch)
			}
		}

		if !m.staging {
			return fmt.Errorf("-patches is only supported with -staging")
		}
	}
	return nil
}

// RunCmd executes a shell command.
func (m tryRunBase) RunCmd(ctx context.Context, name string, args ...string) (stdout, stderr string, err error) {
	var stdoutBuf, stderrBuf bytes.Buffer
	err = m.cmdRunner.RunCommand(ctx, &stdoutBuf, &stderrBuf, "", name, args...)
	stdout = stdoutBuf.String()
	stderr = stderrBuf.String()
	if err != nil {
		return stdout, stderr, errors.Annotate(err, fmt.Sprintf("running `%s %s`", name, strings.Join(args, " "))).Err()
	}
	return stdout, stderr, nil
}
