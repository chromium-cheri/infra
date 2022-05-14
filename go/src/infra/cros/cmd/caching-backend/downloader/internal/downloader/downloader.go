// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package downloader

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"infra/cmdsupport/cmdlib"

	"cloud.google.com/go/storage"
	"github.com/maruel/subcommands"
	"google.golang.org/api/option"
)

// Recovery subcommand: Recovering the devices.
var Download = &subcommands.Command{
	UsageLine: "cache-download",
	ShortDesc: "Download image.",
	LongDesc:  "Download image",
	CommandRun: func() subcommands.CommandRun {
		c := &gsDownload{}
		//c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		//c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.gsBucket, "gs-bucket", "", "GS path to where the payloads are located. Example: chromeos-image-archive")
		c.Flags.StringVar(&c.gsObject, "gs-object", "", "GS path to where the payloads are located. Example: gale-test-ap-tryjob/R88-13597.91.0-b4793606/full_dev_part_KERN.bin.gz")
		c.Flags.StringVar(&c.destPath, "dest-path", "", "local destination path re e located. Example: gale-test-ap-tryjob/R88-13597.91.0-b4793606/full_dev_part_KERN.bin.gz")
		c.Flags.StringVar(&c.credentialFile, "credential-file", "", "credential json file. Example: ./service-credential.json")
		return c
	},
}

type gsDownload struct {
	subcommands.CommandRunBase
	gsBucket       string
	gsObject       string
	destPath       string
	credentialFile string
}

func (c *gsDownload) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *gsDownload) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	c.downloadFile()
	return nil
}

// downloadFile downloads an object to a file.
func (c *gsDownload) downloadFile() error {
	ctx := context.Background()
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(c.credentialFile))
	if err != nil {
		fmt.Println("storage.NewClient: ", err)
		return fmt.Errorf("storage.NewClient: %v", err)
	}
	defer client.Close()
	fmt.Println("storage.NewClient: ", client)
	ctx, cancel := context.WithTimeout(ctx, time.Second*50)
	defer cancel()

	f, err := os.Create(c.destPath)
	if err != nil {
		fmt.Println("os.Create: ", err)
		return fmt.Errorf("os.Create: %v", err)
	}

	rc, err := client.Bucket(c.gsBucket).Object(c.gsObject).NewReader(ctx)
	if err != nil {
		fmt.Println("Object:", c.gsObject, " NewReader err:", err)
		return fmt.Errorf("Object(%q).NewReader: %v", c.gsObject, err)
	}
	defer rc.Close()

	if _, err := io.Copy(f, rc); err != nil {
		return fmt.Errorf("io.Copy: %v", err)
	}

	if err = f.Close(); err != nil {
		return fmt.Errorf("f.Close: %v", err)
	}

	return nil
}
