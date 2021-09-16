// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package shivas

import (
	"fmt"
	"os"
	"os/exec"

	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/paths"
)

// Asset is a group of parameters needed to add an asset to UFS.
type Asset struct {
	Asset     string
	Rack      string
	Zone      string
	Model     string
	Board     string
	Namespace string
	Type      string
}

// CheckAndAdd adds the asset if it does not already exist.
func (a *Asset) CheckAndAdd() error {
	assetMsg, err := a.check()
	if err != nil {
		return errors.Annotate(err, "check and update").Err()
	}
	if len(assetMsg) == 0 {
		return a.add()
	} else {
		fmt.Fprintf(os.Stderr, "Asset already added\n")
	}
	return nil
}

// Check checks for the existence of the UFS asset.
func (a *Asset) check() (string, error) {
	args := (&commands.CommandWithFlags{
		Commands:       []string{paths.ShivasCLI, "get", "asset"},
		PositionalArgs: []string{a.Asset},
		Flags: newSimpleFlagGroup().
			addFlag("rack", a.Rack).
			addFlag("zone", a.Zone).
			addFlag("model", a.Model).
			addFlag("board", a.Board).
			addFlag("namespace", a.Namespace).
			flags,
	}).ToCommand()
	fmt.Fprintf(os.Stderr, "Get asset: run %s\n", args)
	command := exec.Command(args[0], args[1:]...)
	command.Stderr = os.Stderr
	assetMsgBytes, err := command.Output()
	assetMsg := commands.TrimOutput(assetMsgBytes)
	if err != nil {
		return "", errors.Annotate(err, "get asset").Err()
	}
	return assetMsg, nil
}

// Add adds an asset unconditionally to UFS.
func (a *Asset) add() error {
	// Add the asset.
	fmt.Fprintf(os.Stderr, "Adding asset\n")
	args := (&commands.CommandWithFlags{
		Commands: []string{paths.ShivasCLI, "add", "asset"},
		Flags: newSimpleFlagGroup().
			addFlag("model", a.Model).
			addFlag("board", a.Board).
			addFlag("rack", a.Rack).
			addFlag("zone", a.Zone).
			addFlag("name", a.Asset).
			addFlag("namespace", a.Namespace).
			addFlag("type", a.Type).
			flags,
	}).ToCommand()
	fmt.Fprintf(os.Stderr, "Add asset: run %s\n", args)
	command := exec.Command(args[0], args[1:]...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	err := command.Run()
	return errors.Annotate(err, "add asset").Err()
}
