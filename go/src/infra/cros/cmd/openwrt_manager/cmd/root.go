// Copyright 2023 The ChromiumOS Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"github.com/spf13/cobra"

	"go.chromium.org/infra/cros/cmd/openwrt_manager/cmd/release"
)

func RootCmd() (*cobra.Command, error) {

	rootCmd := &cobra.Command{
		Use:           "openwrt_manager",
		Version:       "1.5.0",
		Short:         "Utility for managing OpenWRT images stored in GSC",
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	// Add subcommands
	rootCmd.AddCommand(
		release.RootCmd(),
	)

	return rootCmd, nil
}
