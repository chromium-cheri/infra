// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package subcmds

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/maruel/subcommands"
	"google.golang.org/api/option"

	"go.chromium.org/luci/auth"

	"infra/cmdsupport/cmdlib"
	"infra/cros/satlab/common/site"
	"infra/cros/satlab/common/utils/misc"
)

var SetupCmd = &subcommands.Command{
	UsageLine: `setup`,
	ShortDesc: `Setup Satlab.`,
	CommandRun: func() subcommands.CommandRun {
		r := &SetupRun{}
		return r
	},
}

// SetupRun is the placeholder satlab setup command.
type SetupRun struct {
	subcommands.CommandRunBase
}

// Run runs the command, prints the error if there is one, and returns an exit status.
func (c *SetupRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *SetupRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := context.Background()
	authenticator := auth.NewAuthenticator(ctx, auth.SilentLogin, site.DefaultAuthOptions)
	tokenSource, err := authenticator.TokenSource()
	if errors.Is(err, auth.ErrLoginRequired) {
		return fmt.Errorf("Login required: run `satlab login`")
	}

	fmt.Print(site.SatlabSetupInstruction)

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Please enter your GS Bucket name (for details please read the instructions above): ")
	bucket, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("Failed to read user bucket")
	}
	bucket = strings.ToLower(strings.TrimSpace(bucket))

	// Create key/config folder if did not exist
	if err = runCmd(fmt.Sprintf("sudo mkdir -p %s", site.RecoveryVersionDirectory)); err != nil {
		return fmt.Errorf("Failed to create recovery version folder: %w", err)
	}
	if err = runCmd(fmt.Sprintf("sudo chmod 666 -r %s", site.KeyFolder)); err != nil {
		return fmt.Errorf("Failed to set access for key folder: %w", err)
	}

	// Download and prepare the service account file from user bucket.
	client, err := storage.NewClient(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return fmt.Errorf("storage.NewClient: %w", err)
	}
	defer client.Close()
	sa := fmt.Sprintf("%s/%s", site.KeyFolder, site.SatlabSAFilename)
	if err = downloadGSBucket(ctx, client, bucket, site.SatlabSAFilename, sa); err != nil {
		return fmt.Errorf("Download service account file: %w", err)
	}

	// Create symlink to skylab_drone.json.
	droneSA := fmt.Sprintf("%s/%s", site.KeyFolder, site.SkylabDroneKeyFilename)
	if err = runCmd(fmt.Sprintf("sudo ln -f %s %s", sa, droneSA)); err != nil {
		return fmt.Errorf("Create skylab drone symlink: %w", err)
	}

	//  Download Satlab configuration file.
	cf := fmt.Sprintf("%s/%s", site.KeyFolder, site.SatlabConfigFilename)
	if err = downloadGSBucket(ctx, client, bucket, site.SatlabConfigFilename, cf); err != nil {
		return fmt.Errorf("Download config file: %w", err)
	}

	reboot, _ := misc.AskConfirmation("Do you want to reboot now?")
	if reboot {
		cmd := exec.Command("reboot")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("Fail to reboot Satlab: %w", err)
		}
	} else {
		fmt.Println("You MUST restart to apply start Satlab.")
	}
	return nil
}

// downloadGSBucket downloads file from gs bucket to dest file.
func downloadGSBucket(ctx context.Context, client *storage.Client, bucket, object, dest string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*50)
	defer cancel()
	rc, err := client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return fmt.Errorf("%q Error: %w", object, err)
	}
	defer rc.Close()
	if err = runCmd(fmt.Sprintf("sudo touch %s", dest)); err != nil {
		return err
	}
	if err = runCmd(fmt.Sprintf("sudo chmod 666 %s", dest)); err != nil {
		return err
	}
	f, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("os.Create: %w", err)
	}
	defer f.Close()
	if _, err := io.Copy(f, rc); err != nil {
		return fmt.Errorf("io.Copy: %w", err)
	}
	return nil
}

// runCmd is a wrapper to run a cmd with/without sudo.
func runCmd(c string) error {
	cmd := exec.Command("/bin/sh", "-c", c)
	return cmd.Run()
}
