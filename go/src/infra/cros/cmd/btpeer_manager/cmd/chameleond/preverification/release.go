// Copyright 2025 The ChromiumOS Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package preverification

import (
	"fmt"

	"github.com/spf13/cobra"

	"go.chromium.org/infra/cros/cmd/btpeer_manager/log"
	release "go.chromium.org/infra/cros/cmd/btpeer_manager/release/chameleond"
)

func releaseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "release",
		Short: "Release next bundle to all btpeers",
		Long:  "Remove NextChameleondCommit and nextDutReleaseVersions and start use of new bundle in prod",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {

			// Retrieve the config.
			releaseManager := release.SharedManagerInstance()
			config := releaseManager.Config()

			if len(config.NextDutReleaseVersions) == 0 {
				return fmt.Errorf("NextDutReleaseVersions is empty, failed to release")
			}

			log.Logger.Printf("Update nextDutReleaseVersions to []")
			config.NextDutReleaseVersions = []string{}

			log.Logger.Printf("Removing commit from NextChameleondCommit field")
			config.NextChameleondCommit = ""

			config, err := releaseManager.UpdateConfig(cmd.Context(), config, false)
			if err != nil {
				return err
			}

			return nil
		},
	}
	return cmd
}
