// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/common_lib/interfaces"
	"go.chromium.org/infra/cros/cmd/cros_test_runner/data"
)

const (
	// Crash endpoints.
	crashServerReportUrl = "https://clients2.google.com/cr/report"
	crashServerViewUrl   = "https://crash.corp.google.com"

	// Crash directories.
	systemCrashDir      = "/var/spool/crash/"
	chronosCrashDir     = "/home/chronos/crash/"
	rootUserCrashDir    = "/home/root/*/crash/"
	chronosUserCrashDir = "/home/chronos/u-*/crash/"
)

// FetchCrashesCmd represents process results command.
type FetchCrashesCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	DutServerAddress *labapi.IpEndpoint
	buildState       *build.State

	dutClient testapi.DutServiceClient
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *FetchCrashesCmd) ExtractDependencies(ctx context.Context, ski interfaces.StateKeeperInterface) error {
	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, sk)
	case *data.LocalTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, &sk.HwTestStateKeeper)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *FetchCrashesCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.updateHwTestStateKeeper(ctx, sk)
	case *data.LocalTestStateKeeper:
		err = cmd.updateHwTestStateKeeper(ctx, &sk.HwTestStateKeeper)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during updating for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// Execute executes the command.
func (cmd *FetchCrashesCmd) Execute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Fetch crashes from DUT")
	defer func() { step.End(err) }()

	if cmd.DutServerAddress == nil || cmd.DutServerAddress.Port == 0 || cmd.DutServerAddress.Address == "" {
		logging.Infof(ctx, "CrosDut service not available")
		return nil
	}

	logging.Infof(ctx, "Connecting to CrosDut")
	serverAddress := common.GetServerAddress(cmd.DutServerAddress)
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(ctx, "error during connecting with dut server at %s: %s", serverAddress, err.Error())
		return err
	}
	cmd.dutClient = testapi.NewDutServiceClient(conn)
	if cmd.dutClient == nil {
		return fmt.Errorf("DutServiceClient is nil")
	}

	err = cmd.fetchCrashes(ctx)
	if err != nil {
		logging.Infof(ctx, "Failed to fetch crashes %v", err)
	}

	return nil
}

// extractDepsFromHwTestStateKeeper extracts cmd deps from hw test state keeper.
func (cmd *FetchCrashesCmd) extractDepsFromHwTestStateKeeper(ctx context.Context, sk *data.HwTestStateKeeper) error {
	if sk.BuildState == nil {
		return fmt.Errorf("sk.BuildState cannot be nil")
	}
	cmd.buildState = sk.BuildState
	cmd.DutServerAddress = &labapi.IpEndpoint{}
	common.LogWarningIfErr(ctx, common.InjectDependencies(cmd.DutServerAddress, sk.Injectables, []*testapi.DynamicDep{
		{
			Key:   "",
			Value: common.NewPrimaryDeviceIdentifier().GetCrosDutServer(),
		},
	}))
	return nil
}

func (cmd *FetchCrashesCmd) updateHwTestStateKeeper(
	ctx context.Context,
	sk *data.HwTestStateKeeper) error {
	return nil
}

func NewFetchCrashesCmd() *FetchCrashesCmd {
	abstractCmd := interfaces.NewAbstractCmd(FetchCrashesCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &FetchCrashesCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}

type fullCrash struct {
	// info is the metadata for the crash.
	info *testapi.CrashInfo
	// blob is the *combined* blobs for the crash. That is, if FetchCrashes
	// sent a file across 3 CrashBlob protos, it will only be represented
	// in one here.
	blobs []*testapi.CrashBlob
}

func (cmd *FetchCrashesCmd) fetchCrashes(ctx context.Context) error {
	req := testapi.FetchCrashesRequest{
		FetchCore: false,
	}

	logging.Infof(ctx, "Calling FetchCrashes")
	stream, err := cmd.dutClient.FetchCrashes(ctx, &req)
	if err != nil {
		if status.Code(err) == codes.Unimplemented {
			return nil
		}
		return errors.Annotate(err, "run FetchCrashes").Err()
	}

	logging.Infof(ctx, "Reading FetchCrashes response")
	var lastCrashID int64 = -1
	var crashInfo *testapi.CrashInfo
	// crashBlobs maps the blob's filename to the full blob struct. It is
	// used to combine files split across multiple blobs.
	crashBlobs := map[string]*testapi.CrashBlob{}
readStream:
	for {
		resp, err := stream.Recv()
		switch err {
		case nil:
			if lastCrashID != resp.CrashId {
				// We've started to receive a new crash, so we've gotten all of the prior one.
				// Process it.
				if lastCrashID != -1 {
					err := cmd.processCrash(ctx, crashInfo, crashBlobs)
					if err != nil {
						logging.Errorf(ctx, "Failed to process crash: %s. Will continue to process others, if any.", err)
					}
				}
				lastCrashID = resp.CrashId
				crashInfo = nil
				crashBlobs = map[string]*testapi.CrashBlob{}
			}
			switch x := resp.Data.(type) {
			case *testapi.FetchCrashesResponse_Crash:
				if crashInfo != nil {
					logging.Errorf(ctx, "Found two CrashInfos for crash %d. Second exec: %s", lastCrashID, x.Crash.ExecName)
				} else {
					crashInfo = x.Crash
					logging.Infof(ctx, "Starting to process crash %d (exec %s)", lastCrashID, crashInfo.ExecName)
				}
			case *testapi.FetchCrashesResponse_Blob:
				// Reassemble the blob into one proto.
				if crashBlobs[x.Blob.Filename] == nil {
					crashBlobs[x.Blob.Filename] = x.Blob
				} else {
					crashBlobs[x.Blob.Filename].Blob = append(crashBlobs[x.Blob.Filename].Blob, x.Blob.Blob...)
				}
			case *testapi.FetchCrashesResponse_Core:
				logging.Errorf(ctx, "Unexpected coredump for crash %d. Ignoring.", lastCrashID)
			default:
				logging.Errorf(ctx, "Unexpected crash response of type %T for crash %d", x, lastCrashID)
			}
		case io.EOF:
			break readStream
		default:
			if status.Code(err) == codes.Unimplemented {
				return nil
			}
			return errors.Annotate(err, "read FetchCrashes response").Err()
		}
	}

	logging.Infof(ctx, "Removing uploaded crashes")
	if err := cmd.removeCrashes(ctx); err != nil {
		// Don't return an error here, because we still successfully
		// processed the crashes.
		logging.Errorf(ctx, "Failed to clean up crashes: %s", err)
	}

	logging.Infof(ctx, "Completing successfully")

	return nil
}

// removeCrashes empties out all accessible crash directories on the DUT
func (cmd *FetchCrashesCmd) removeCrashes(ctx context.Context) error {
	// Some of these directories may not exist (e.g. if the user isn't logged in), and that's okay.
	crashDirs := []string{systemCrashDir, chronosCrashDir, rootUserCrashDir, chronosUserCrashDir}

	req := testapi.ExecCommandRequest{
		Command: fmt.Sprintf(`/usr/bin/find %s -maxdepth 1 -type f -delete`, strings.Join(crashDirs, " ")),
	}

	stream, err := cmd.dutClient.ExecCommand(ctx, &req)
	if err != nil {
		return errors.Annotate(err, "remove crash files").Err()
	}

	// Ensure command finishes, but don't check exit code -- the find may fail if some directories don't exist, and that's okay.
readStream:
	for {
		_, err := stream.Recv()
		switch err {
		case nil:
			// do nothing
		case io.EOF:
			break readStream
		default:
			return errors.Annotate(err, "running ExecDutCommand").Err()
		}
	}
	return nil
}

// processCrash evaluates a fully-received crash, writes it to |dir|/crashes, uploads
// it if requested, and gives back an appropriate CrashSummary.
func (cmd *FetchCrashesCmd) processCrash(ctx context.Context, info *testapi.CrashInfo, crashBlobs map[string]*testapi.CrashBlob) error {
	logging.Infof(ctx, "Processing full crash for exec %s", info.ExecName)
	var blobs []*testapi.CrashBlob
	for _, b := range crashBlobs {
		blobs = append(blobs, b)
	}

	// TODO(b/413179329): Skip reporting userspace crashes for non-release
	// builds as the crashes are not actionable without its symbols.
	url, err := cmd.uploadCrash(ctx, fullCrash{info: info, blobs: blobs})
	if err != nil {
		return errors.Annotate(err, "uploading crash for %s", info.ExecName).Err()
	}
	logging.Infof(ctx, "Uploaded %s", url)
	return nil
}

// uploadCrash uploads the given crash to provided crash server url.
// It returns the URL at which the uploaded crash can be found.
func (cmd *FetchCrashesCmd) uploadCrash(ctx context.Context, crash fullCrash) (string, error) {
	buf, contentType, err := cmd.formatCrashForUpload(crash)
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

	// Do the Post request. cannot use http.Post() because it doesn't let us
	// specify the Content-Encoding header.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, crashServerReportUrl, &toUpload)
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
		return "", errors.Fmt("server returned %s", resp.Status)
	}
	var id strings.Builder
	if _, err := io.Copy(&id, resp.Body); err != nil {
		return "", errors.Annotate(err, "server succeeded but could not read response body").Err()
	}
	resp.Body.Close()

	return crashServerViewUrl + "/" + id.String(), nil
}

// formatCrashForUpload takes the provided crash and turns it into a byte slice suitable for POSTing to crash/.
// The format should match that of Sender::CreateCrashFormData in platform2/crash-reporter
func (cmd *FetchCrashesCmd) formatCrashForUpload(crash fullCrash) (buf bytes.Buffer, contentType string, err error) {
	w := multipart.NewWriter(&buf)
	defer w.Close()

	// create a new slice of fields to upload, including those that are
	// separated out in the proto. We use a new slice because we don't want
	// to edit the existing one in the proto.
	fieldsToUpload := []*testapi.CrashMetadata{
		{Key: "exec_name", Text: crash.info.ExecName},
		// Lab test crashes are reported with the suffix "_Test".
		{Key: "prod", Text: fmt.Sprintf("%s_Test", crash.info.Prod)},
		{Key: "ver", Text: crash.info.Ver},
		{Key: "sig", Text: crash.info.Sig},
		{Key: "in_progress_integration_test", Text: crash.info.InProgressIntegrationTest},
		{Key: "collector", Text: crash.info.Collector},
		// Add a special key to indicate that this was uploaded from a
		// hardware test run (to enable filtering of these crashes).
		{Key: "hwtest_suite_run", Text: "true"},
		// Add a special key to access the test logs.
		{Key: "build_id", Text: strconv.FormatInt(cmd.buildState.Build().Id, 10)},
	}
	fieldsToUpload = append(fieldsToUpload, crash.info.Fields...)

	for _, meta := range fieldsToUpload {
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

	contentType = w.FormDataContentType()
	return
}
