// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/phosphorus"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/google"
	"google.golang.org/grpc"
)

// FetchCrashes subcommand: fetches crashes from a DUT, optionally uploading them.
var FetchCrashes = &subcommands.Command{
	UsageLine: "fetch-crashes -input_json /path/to/input.json -output_json /path/to/output.json",
	ShortDesc: "Fetch crashes from a DUT, optionally uploading them to http://crash/.",
	LongDesc: `Fetch crashes from a DUT, optionally uploading them to http://crash/.

Uses the TLS FetchCrashes API to retrieve crashes from a specified DUT and,
depending on settings in the input proto, may upload them to http://crash/ for
internal debugging.`,
	CommandRun: func() subcommands.CommandRun {
		c := &fetchCrashesRun{}
		c.Flags.StringVar(&c.inputPath, "input_json", "", "Path that contains JSON encoded test_platform.phosphorus.FetchCrashesRequest")
		c.Flags.StringVar(&c.outputPath, "output_json", "", "Path to write JSON encoded test_platform.phosphorus.FetchCrashesResponse to")
		return c
	},
}

type fetchCrashesRun struct {
	commonRun
}

func (c *fetchCrashesRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.validateArgs(); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return 1
	}

	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, args, env); err != nil {
		logApplicationError(ctx, a, err)
		return 1
	}
	return 0
}

const (
	uploadAddressProd    = "https://clients2.google.com/cr/report"
	uploadAddressStaging = "https://clients2.google.com/cr/staging_report"
)

func (c *fetchCrashesRun) innerRun(ctx context.Context, args []string, env subcommands.Env) error {
	var r phosphorus.FetchCrashesRequest
	if err := readJSONPb(c.inputPath, &r); err != nil {
		return err
	}
	if err := validateFetchCrashesRequest(r); err != nil {
		return err
	}

	if d := google.TimeFromProto(r.Deadline); !d.IsZero() {
		var c context.CancelFunc
		logging.Infof(ctx, "Running with deadline %s (current time: %s)", d, time.Now().UTC())
		ctx, c = context.WithDeadline(ctx, d)
		defer c()
	}

	resp, err := runTLSFetchCrashes(ctx, r, tlsConfig{
		Port: tlsPort,
	})
	if err != nil {
		return err
	}

	return writeJSONPb(c.outputPath, resp)
}

func validateFetchCrashesRequest(r phosphorus.FetchCrashesRequest) error {
	missingArgs := getCommonMissingArgs(r.Config)

	if r.DutHostname == "" {
		missingArgs = append(missingArgs, "DUT hostname")
	}

	if len(missingArgs) > 0 {
		return fmt.Errorf("no %s provided", strings.Join(missingArgs, ", "))
	}

	return nil
}

type fullCrash struct {
	// info is the metadata for the crash.
	info *tls.CrashInfo
	// blob is the *combined* blobs for the crash. That is, if FetchCrashes
	// sent a file across 3 CrashBlob protos, it will only be represented
	// in one here.
	blobs []*tls.CrashBlob
}

func runTLSFetchCrashes(ctx context.Context, r phosphorus.FetchCrashesRequest, tc tlsConfig) (*phosphorus.FetchCrashesResponse, error) {
	uploadCrashes := r.UploadCrashes
	req := tls.FetchCrashesRequest{
		Dut:       r.DutHostname,
		FetchCore: false,
	}

	conn, err := grpc.Dial(fmt.Sprintf("localhost:%d", tc.Port), grpc.WithInsecure())
	if err != nil {
		return nil, errors.Annotate(err, "run TLS FetchCrashes").Err()
	}
	defer conn.Close()

	cl := tls.NewCommonClient(conn)

	// TODO(mutexlox): The FetchCrashes call will *not* remove the crashes
	// or otherwise mark them as "already fetched". How can we avoid uploading
	// the same crash repeatedly?
	stream, err := cl.FetchCrashes(ctx, &req)
	if err != nil {
		// Errors here indicate a failure in starting the operation, not failure
		// in the provision attempt.
		return nil, errors.Annotate(err, "run TLS FetchCrashes").Err()
	}

	var lastCrashID int64 = -1
	var crashInfo *tls.CrashInfo
	// crashBlobs maps the blob's filename to the full blob struct. It is
	// used to combine files split across multiple blobs.
	crashBlobs := map[string]*tls.CrashBlob{}
	var crashIds []string
ReadStream:
	for {
		resp, err := stream.Recv()
		switch err {
		case nil:
			if lastCrashID != resp.CrashId {
				if lastCrashID != -1 && uploadCrashes {
					var blobs []*tls.CrashBlob
					for _, b := range crashBlobs {
						blobs = append(blobs, b)
					}

					url, err := uploadCrash(ctx, fullCrash{info: crashInfo, blobs: blobs}, r.UseStaging)
					if err != nil {
						// TODO(mutexlox): retry?
						logging.Errorf(ctx, "Failed to upload crash: %s. Will continue to upload others, if any.", err)
					} else {
						crashIds = append(crashIds, url)
					}
				}
				lastCrashID = resp.CrashId
				crashInfo = nil
				crashBlobs = map[string]*tls.CrashBlob{}
			}
			switch x := resp.Data.(type) {
			case *tls.FetchCrashesResponse_Crash:
				if crashInfo != nil {
					logging.Errorf(ctx, "Found two CrashInfos for crash %d", resp.CrashId)
				} else {
					crashInfo = x.Crash
				}
			case *tls.FetchCrashesResponse_Blob:
				// Reassemble the blob into one proto.
				if crashBlobs[x.Blob.Filename] == nil {
					crashBlobs[x.Blob.Filename] = x.Blob
				} else {
					crashBlobs[x.Blob.Filename].Blob = append(crashBlobs[x.Blob.Filename].Blob, x.Blob.Blob...)
				}
			case *tls.FetchCrashesResponse_Core:
				logging.Infof(ctx, "Not uploading coredump for crash %d", resp.CrashId)
			default:

			}
		case io.EOF:
			break ReadStream
		default:
			return nil, errors.Annotate(err, "read TLS FetchCrashes response").Err()
		}
	}

	return &phosphorus.FetchCrashesResponse{State: phosphorus.FetchCrashesResponse_SUCCEEDED, UploadUrls: crashIds}, nil
}

func uploadCrash(ctx context.Context, crash fullCrash, useStaging bool) (string, error) {
	buf, contentType, err := formatCrashForUpload(ctx, crash)
	if err != nil {
		return "", errors.Annotate(err, "build POST form").Err()
	}

	// Attempt to compress the data, falling back to sending uncompressed
	// data if compression fails.
	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	didCompress := true
	if _, err := zw.Write(buf.Bytes()); err != nil {
		logging.Errorf(ctx, "Failed to compress data. Sending uncompressed.")
		didCompress = false
	} else if err := zw.Close(); err != nil {
		logging.Errorf(ctx, "Failed to compress data. Sending uncompressed.")
		didCompress = false
	}

	toUpload := compressed
	if !didCompress {
		toUpload = buf
	}

	// Choose destination based on specified flags.
	url := uploadAddressProd
	if useStaging {
		url = uploadAddressStaging
	}

	// Do the Post request cannot use http.Post() because it doesn't let us
	// specify the Content-Encoding header.
	req, err := http.NewRequest(http.MethodPost, url, &toUpload)
	if err != nil {
		return "", errors.Annotate(err, "creating upload request").Err()
	}
	req.Header.Set("Content-Type", contentType)
	if didCompress {
		req.Header.Set("Content-Encoding", "gzip")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", errors.Annotate(err, "uploading crash").Err()
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", errors.Annotate(err, "server returned %s", resp.Status).Err()
	}
	var id strings.Builder
	if _, err := io.Copy(&id, resp.Body); err != nil {
		return "", errors.Annotate(err, "server succeeded but could not read response body").Err()
	}
	resp.Body.Close()

	base := "https://crash.corp.google.com/"
	if useStaging {
		base = "https://crash-staging.corp.google.com/"
	}
	return base + id.String(), nil
}

// formatCrashForUpload takes the provided crash and turns it into a byte slice suitable for POSTing to crash/.
// The format should match that of Sender::CreateCrashFormData in platform2/crash-reporter
func formatCrashForUpload(ctx context.Context, crash fullCrash) (buf bytes.Buffer, contentType string, err error) {
	w := multipart.NewWriter(&buf)

	contentType = ""

	// Add the fields that were separated out into the array with the rest of them.
	crash.info.Fields = append(crash.info.Fields, &tls.CrashMetadata{Key: "exec_name", Text: crash.info.ExecName})
	crash.info.Fields = append(crash.info.Fields, &tls.CrashMetadata{Key: "prod", Text: crash.info.Prod})
	crash.info.Fields = append(crash.info.Fields, &tls.CrashMetadata{Key: "ver", Text: crash.info.Ver})
	crash.info.Fields = append(crash.info.Fields, &tls.CrashMetadata{Key: "sig", Text: crash.info.Sig})
	crash.info.Fields = append(crash.info.Fields, &tls.CrashMetadata{Key: "in_progress_integration_test", Text: crash.info.InProgressIntegrationTest})
	crash.info.Fields = append(crash.info.Fields, &tls.CrashMetadata{Key: "collector", Text: crash.info.Collector})

	// Add a special key to indicate that this was uploaded from a hardware
	// test run to enable filtering of these results.
	crash.info.Fields = append(crash.info.Fields, &tls.CrashMetadata{Key: "hwtest_suite_run", Text: "true"})

	for _, meta := range crash.info.Fields {
		var fw io.Writer
		if fw, err = w.CreateFormField(meta.Key); err != nil {
			err = errors.Annotate(err, "add %s field", meta.Key).Err()
			return
		}
		if _, err = io.WriteString(fw, meta.Text); err != nil {
			err = errors.Annotate(err, "write %s field", meta.Text).Err()
			return
		}
	}

	var fw io.Writer
	for _, b := range crash.blobs {
		if fw, err = w.CreateFormFile(b.Key, b.Filename); err != nil {
			err = errors.Annotate(err, "add %s blob", b.Filename).Err()
			return
		}
		if _, err = io.Copy(fw, bytes.NewReader(b.Blob)); err != nil {
			err = errors.Annotate(err, "write %s field", b.Filename).Err()
			return
		}
	}

	w.Close()
	contentType = w.FormDataContentType()
	return
}
