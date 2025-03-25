// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package meta contains functionality around management of the Satlab CLI
// binary itself.
package meta

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"

	"go.chromium.org/infra/cros/satlab/common/utils/misc"
)

// SkipAutoUpdateEnvVar is the env var we look at to determine if we should not
// attempt to autoupdate.
var SkipAutoUpdateEnvVar = "SKIP_AUTO_UPDATE"
var CipdSatLabBinaryPath = CipdRoot + "/satlab"

func shouldUpdate() bool {
	return !misc.BoolVal(os.Getenv(SkipAutoUpdateEnvVar))
}

// UpdateThenRun performs an upgrade of CLI tools (if applicable) and then
// executes the user's command.
func UpdateThenRun(app *cli.Application) int {
	if shouldUpdate() {
		updated, err := attemptUpdate(app)
		if !updated || err != nil {
			return subcommands.Run(app, nil)
		}
		fmt.Println("Updated satlab CLI.")
		if err := reExecuteBinary(); err != nil {
			return 1
		}
		return 0
	}
	return subcommands.Run(app, nil)
}

// attemptUpdate attempts to update the satlab binary and returns true if an update was performed.
func attemptUpdate(app *cli.Application) (bool, error) {
	oldHash, err := calculateFileHash(CipdSatLabBinaryPath)
	if err != nil {
		return false, fmt.Errorf("failed to calculate old binary hash: %w", err)
	}

	_ = subcommands.Run(app, []string{"upgrade", "-silent"})

	newHash, err := calculateFileHash(CipdSatLabBinaryPath)
	if err != nil {
		return false, fmt.Errorf("failed to calculate new binary hash: %w", err)
	}
	return oldHash != newHash, nil
}

// reExecuteBinary re-executes the current binary with the same arguments.
func reExecuteBinary() error {
	args := os.Args[1:]
	cmd := exec.Command(CipdSatLabBinaryPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to re-execute updated binary: %v\n", err)
		return err
	}
	return nil
}

// calculateFileHash calculates the SHA256 hash of a file.
func calculateFileHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}
