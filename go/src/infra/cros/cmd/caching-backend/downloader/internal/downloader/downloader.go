// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package downloader handles data transfer from google cloud storage to local storage.
// It also serve as upstream to nginx server in fleet cache service.
package downloader

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"time"

	"infra/cmdsupport/cmdlib"

	"go.chromium.org/luci/common/errors"

	"cloud.google.com/go/storage"
	"github.com/maruel/subcommands"
	"google.golang.org/api/option"
)

// archive-server subcommand: start downloader server to download object from google cloud.
var ArchiveServer = &subcommands.Command{
	UsageLine: "archive-server",
	ShortDesc: "start a server",
	LongDesc:  "start a archive server.",
	CommandRun: func() subcommands.CommandRun {
		c := &archiveServer{}
		c.Flags.StringVar(&c.credentialFile, "credential-file", "", "credential json file. Example: ./service-credential.json")
		c.Flags.StringVar(&c.port, "port", "80", "listening port e.g 80 or 8080")
		return c
	},
}

type archiveServer struct {
	subcommands.CommandRunBase
	// service account credential used for authentication
	credentialFile string
	// port which archive server is serving
	port string
}

func (c *archiveServer) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *archiveServer) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", c.downloadHandler)
	fmt.Println("starting archive-server:")
	err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%s", c.port), mux)
	return err
}

func (c *archiveServer) downloadHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("got / request\n")
	fields := strings.Split(r.URL.Path, "/")
	if len(fields) < 2 {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	action := fields[1]
	bucket := fields[2]
	object := strings.Join(fields[3:], "/")
	query := r.URL.RawQuery
	queryFile := r.URL.Query().Get("file")
	fmt.Println("query:", query, "bucket:", bucket, "object:", object, "file:", queryFile)
	switch action {
	case "download":
		if queryFile == "" {
			if err := c.downloadGSToBody(r.Context(), bucket, object, w); err != nil {
				//TODO(bniche): handle object do not exist case.
				w.WriteHeader(http.StatusInternalServerError)
				io.WriteString(w, fmt.Sprintf("%s", err))

			}
		} else {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, fmt.Sprintf("download does not support file query. %s", query))
		}
	default:
		w.WriteHeader(http.StatusNotFound)
	}
	return
}

//downloadGSToBody download gs object and write to http response body.
func (c *archiveServer) downloadGSToBody(ctx context.Context, bucket string, object string, w http.ResponseWriter) error {
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(c.credentialFile))
	if err != nil {
		return fmt.Errorf("storage client failed: %v", err)
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(ctx, time.Second*30)
	defer cancel()
	rc, err := client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return fmt.Errorf("reader failed: %v", err)
	}
	defer rc.Close()
	fileBytes, err := ioutil.ReadAll(rc)
	if err != nil {
		return fmt.Errorf("read all failed: %v", err)
	}
	w.Header().Set("Content-Type", rc.Attrs.ContentType)
	w.WriteHeader(http.StatusOK)
	w.Write(fileBytes)
	return nil
}

// download subcommand: download object from google cloud.
var Download = &subcommands.Command{
	UsageLine: "download",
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
	// See Download subcmmand for variable usage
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
