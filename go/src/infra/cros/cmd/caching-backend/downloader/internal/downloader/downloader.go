// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package downloader

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"time"

	"infra/cmdsupport/cmdlib"

	"go.chromium.org/luci/common/errors"

	"cloud.google.com/go/storage"
	"github.com/maruel/subcommands"
	"google.golang.org/api/option"
)

// cache-download subcommand: download object from google cloud.
var Download = &subcommands.Command{
	UsageLine: "cache-download",
	ShortDesc: "Download image.",
	LongDesc:  "Download image",
	CommandRun: func() subcommands.CommandRun {
		c := &gsDownload{}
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
	ctx := context.Background()
	err := downloadGS(ctx, c.gsBucket, c.gsObject, c.destPath, c.credentialFile)
	return errors.Annotate(err, "download from gs failed").Err()
}

// downloadGS: given bucket, object, credentialFile, data is saved to destPath
func downloadGS(ctx context.Context, bucket string, object string, destPath string, credentialFile string) error {
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(credentialFile))
	if err != nil {
		fmt.Println("storage.NewClient: ", err)
		return fmt.Errorf("storage.NewClient: %v", err)
	}

	defer client.Close()
	ctx, cancel := context.WithTimeout(ctx, time.Second*30)
	defer cancel()

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("os.Create: %v", err)
	}

	rc, err := client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return fmt.Errorf("Object(%q).NewReader: %v", object, err)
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

var Extract = &subcommands.Command{
	UsageLine: "extract-tar",
	ShortDesc: "Extract ",
	LongDesc:  "Download image",
	CommandRun: func() subcommands.CommandRun {
		c := &tarExtract{}
		c.Flags.StringVar(&c.tarPath, "tar-path", "", "tar file path")
		c.Flags.StringVar(&c.fileName, "extract-file", "", "file to be extract")
		c.Flags.StringVar(&c.destPath, "dest-path", "", "destination file name of extracted file")
		return c
	},
}

type tarExtract struct {
	subcommands.CommandRunBase
	tarPath  string
	fileName string
	destPath string
}

func (c *tarExtract) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}
func (c *tarExtract) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := context.Background()
	var err error
	if c.fileName == "" {
		err = unTar(ctx, c.tarPath, c.destPath)
	} else {
		err = extractFileFromTar(ctx, c.tarPath, c.fileName, c.destPath)
	}
	return errors.Annotate(err, "extract file failed").Err()
}

// extractFileFromTar: given tarPath, fileName. only fileName data is extracted and saved to destPath
func extractFileFromTar(ctx context.Context, tarPath string, fileName string, destPath string) error {
	tarF, err := os.Open(tarPath)
	if err != nil {
		return errors.Annotate(err, "getFileFromTar fail to open file").Err()
	}
	defer tarF.Close()
	tarReader := tar.NewReader(tarF)
	for {
		header, err := tarReader.Next()
		if err != nil {
			return errors.Annotate(err, "getFileFromeTar reader failed next").Err()
		}
		if header.Name == fileName && header.Typeflag == tar.TypeReg {
			destF, err := os.Create(destPath)
			if err != nil {
				return errors.Annotate(err, "getFileFromTar create file failed").Err()
			}
			defer destF.Close()
			if _, err := io.Copy(destF, tarReader); err != nil {
				return errors.Annotate(err, "getFileFromTar copy file failed").Err()
			}
			return nil
		}
	}
}

// unTar: given tarPath, fileName. only fileName data is extracted and saved to destDir
func unTar(ctx context.Context, tarPath string, destDir string) error {
	tarF, err := os.Open(tarPath)
	if err != nil {
		return errors.Annotate(err, "unTar fail to open tar").Err()
	}
	defer tarF.Close()
	tarReader := tar.NewReader(tarF)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			return nil
		} else if err != nil {
			return errors.Annotate(err, "unTar reader failed next").Err()
		}
		destPath := path.Join(destDir, header.Name)
		info := header.FileInfo()
		if info.IsDir() {
			if err = os.MkdirAll(destPath, info.Mode()); err != nil {
				return errors.Annotate(err, "unTar failed mkdir").Err()
			}
		} else {
			destF, err := os.Create(destPath)
			if err != nil {
				return errors.Annotate(err, "getFileFromTar create file failed").Err()
			}
			defer destF.Close()
			if _, err := io.Copy(destF, tarReader); err != nil {
				return errors.Annotate(err, "getFileFromTar copy file failed").Err()
			}
		}
	}
}
