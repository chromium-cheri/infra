// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package reproxyexec executes cmd with reproxy.
package reproxyexec

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	cpb "github.com/bazelbuild/remote-apis-sdks/go/api/command"
	"github.com/bazelbuild/remote-apis-sdks/go/pkg/command"
	"github.com/bazelbuild/remote-apis-sdks/go/pkg/retry"
	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	log "github.com/golang/glog"
	"github.com/golang/protobuf/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/build/siso/execute"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/reapi/digest"
	"infra/build/siso/sync/semaphore"
	ppb "infra/third_party/reclient/api/proxy"
)

// Semaphore enforces a limit on parallel digest calculations to prevent an OOM.
var Semaphore = semaphore.New("reproxyexec-digest", runtime.NumCPU()*10)

const (
	// dialTimeout defines the timeout we'd like to use to dial reproxy.
	dialTimeout = 3 * time.Minute
	// grpcMaxMsgSize is the max value of gRPC response that can be received by the client (in bytes).
	grpcMaxMsgSize = 1024 * 1024 * 32 // 32MB (default is 4MB)
	// wrapperOverheadKey is the key for the wrapper overhead metric passed to the proxy.
	wrapperOverheadKey = "WrapperOverhead"
)

var (
	backoff     = retry.ExponentialBackoff(1*time.Second, 15*time.Second, retry.Attempts(10))
	shouldRetry = func(err error) bool {
		if err == context.DeadlineExceeded {
			return true
		}
		s, ok := status.FromError(err)
		if !ok {
			return false
		}
		switch s.Code() {
		case codes.Canceled, codes.Unknown, codes.DeadlineExceeded, codes.Aborted,
			codes.Unavailable, codes.ResourceExhausted:
			return true
		default:
			return false
		}
	}
)

// ReproxyExec is executor with reproxy.
type ReproxyExec struct {
	serverAddr string
}

// New creates new remote executor.
func New(ctx context.Context, serverAddr string) *ReproxyExec {
	return &ReproxyExec{
		serverAddr: serverAddr,
	}
}

// Run runs a cmd.
func (re *ReproxyExec) Run(ctx context.Context, cmd *execute.Cmd) error {
	// log.Errorf("enter reproxyexec")
	ctx, span := trace.NewSpan(ctx, "reproxy-exec")
	defer span.Close(nil)

	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()

	// Create gRPC connection with the provided address.
	// (Apart from HTTP this can also be a Unix socket or Windows named pipe.)
	//log.Errorf("about to dial %s\n", re.serverAddr)
	conn, err := DialContext(ctx, re.serverAddr)
	if err != nil {
		fmt.Printf("Fail to dial %s: %v %v\n", re.serverAddr, err, context.Cause(ctx))
		log.Fatalf("Fail to dial %s: %v", re.serverAddr, err)
	}
	defer conn.Close()

	// Create reproxy client over this connection.
	proxy := ppb.NewCommandsClient(conn)
	//ctx = context.Background()

	resp, err := runCommand(ctx, proxy, cmd)
	// if cOpts.ActionLog != "" && resp.ActionLog != nil {
	// 	if err := os.WriteFile(cOpts.ActionLog, []byte(protoencoding.TextWithIndent.Format(resp.ActionLog)), 0644); err != nil {
	// 		log.Errorf("Failed to write reproxy action log %v", cOpts.ActionLog)
	// 	}
	// }

	// TODO: handle issues eg resp was stderr:"reclient[ff178aec-0486-490f-a58a-21ac4128e1b8]: RemoteErrorResultStatus: checking the action cache: rpc error: code = Unauthenticated desc = rpc error: code = Unauthenticated desc = transport: expired / unavailable prod creds\n" result:{status:REMOTE_ERROR exit_code:45 msg:"checking the action cache: rpc error: code = Unauthenticated desc = rpc error: code

	blah := proto.MarshalTextString(resp)
	fmt.Printf("** resp was\n%s", blah)
	err = re.processResponse(ctx, cmd, resp, err)
	if err != nil {
		//log.Fatalf("Command failed: %v", err)
		log.Errorf("Command failed for cmd \"%s\": %v", cmd.Desc, err)
	}
	return err
}

// Proxy is the interface of the RE Proxy API.
type Proxy interface {
	RunCommand(context.Context, *ppb.RunRequest, ...grpc.CallOption) (*ppb.RunResponse, error)
}

// runCommand runs a command through the RE proxy.
func runCommand(ctx context.Context, proxy Proxy, cmd *execute.Cmd) (*ppb.RunResponse, error) {
	req, err := createRequest(cmd)
	if err != nil {
		return nil, err
	}
	blah := proto.MarshalTextString(req)
	var resp *ppb.RunResponse
	err = retry.WithPolicy(ctx, shouldRetry, backoff, func() error {
		resp, err = proxy.RunCommand(ctx, req)
		return err
	})
	if cmd.Desc == "CC obj/third_party/wayland/wayland_private/wayland-os.o" || resp.GetResult().ExitCode == 35 {
		fmt.Println(blah)
	}
	return resp, err
}

// plpb "infra/build/siso/execute/reproxyexec/proto/api/log"
//
// func entriesFromRemoteMetadata(ctx context.Context, ds hashfs.DataSource, cmd *execute.Cmd, result *plpb.RemoteMetadata) []merkletree.Entry {
// 	var entries []merkletree.Entry
// 	// TODO: somehow handle symlinks?
// 	for f, digest := range result.OutputFileDigests {
// 		if digest == "" {
// 			continue
// 		}
// 		fname := filepath.Join(cmd.Dir, f)
// 		entries = append(entries, merkletree.Entry{
// 			Name:         fname,
// 			Data:         ds.DigestData(digest.FromProto(f.Digest), fname),
// 			// IsExecutable: f.IsExecutable,
// 		})
// 	}
// 	for d, _ := range result.OutputDirectoryDigests {
// 		// It just needs to add the directories here because it assumes that they have already been expanded by ninja State.
// 		dname := filepath.Join(c.Dir, d.Path)
// 		entries = append(entries, merkletree.Entry{
// 			Name: dname,
// 		})
// 	}
// 	return entries
// }

func createRequest(cmd *execute.Cmd) (*ppb.RunRequest, error) {
	filteredInputs := make([]string, len(cmd.Inputs))
	for _, input := range cmd.Inputs {
		if input != "." {
			filteredInputs = append(filteredInputs, input)
		}
	}
	filteredToolInputs := make([]string, len(cmd.ToolInputs))
	for _, input := range cmd.ToolInputs {
		if input != "." {
			filteredToolInputs = append(filteredToolInputs, input)
		}
	}

	// TODO(b/273407069): not everything is a tool. use the current label for input from rewrapper cfg or elsewhere.
	labels := map[string]string{"type": "tool"}
	c := &cpb.Command{
		Identifiers: &cpb.Identifiers{
			CommandId: cmd.ID,
		},
		ExecRoot: cmd.ExecRoot,
		Input: &cpb.InputSpec{
			Inputs: filteredInputs,
		},
		Output: &cpb.OutputSpec{
			OutputFiles: cmd.Outputs,
		},
		Args:             cmd.Args,
		ExecutionTimeout: int32(cmd.Timeout.Seconds()),
		WorkingDirectory: cmd.Dir,
		Platform:         cmd.Platform,
	}
	strategy := ppb.ExecutionStrategy_UNSPECIFIED
	// TODO(b/273407069): temporarily hardcoded to remote. instead get execution strategy from rewrapper cfg or elsewhere.
	if res, ok := ppb.ExecutionStrategy_Value_value[strings.ToUpper("remote")]; ok {
		strategy = ppb.ExecutionStrategy_Value(res)
	}
	md := &ppb.Metadata{EventTimes: map[string]*cpb.TimeInterval{
		wrapperOverheadKey: {From: command.TimeToProto(time.Now())},
	}}
	md.Environment = os.Environ()
	return &ppb.RunRequest{
		Command: c,
		Labels:  labels,
		ExecutionOptions: &ppb.ProxyExecutionOptions{
			ExecutionStrategy: strategy,
			CompareWithLocal:  false,
			NumLocalReruns:    0,
			NumRemoteReruns:   0,
			RemoteExecutionOptions: &ppb.RemoteExecutionOptions{
				AcceptCached: !cmd.SkipCacheLookup,
				DoNotCache:   cmd.DoNotCache,
				// TODO(b/273407069): make this configurable, use siso download strategy config?
				DownloadOutputs:              true,
				Wrapper:                      cmd.RemoteWrapper,
				CanonicalizeWorkingDir:       cmd.CanonicalizeDir,
				PreserveUnchangedOutputMtime: false,
			},
			LogEnvironment: false,
			// Necessary for metadata such as digests to be returned.
			IncludeActionLog: true,
		},
		ToolchainInputs: filteredToolInputs,
		Metadata:        md,
	}, nil
}

func (re *ReproxyExec) processResponse(ctx context.Context, cmd *execute.Cmd, response *ppb.RunResponse, err error) error {
	if response == nil {
		return errors.New("no response")
	}

	cached := response.GetResult().GetStatus() == cpb.CommandResultStatus_CACHE_HIT
	if response.GetResult().GetExitCode() == 0 && err == nil {
		clog.Infof(ctx, "exit=%d cache=%t", response.GetResult().GetExitCode(), cached)
	} else {
		clog.Warningf(ctx, "exit=%d cache=%t response=%v err:%v", response.GetResult().GetExitCode(), cached, response, err)
	}

	// TODO(b/273407069): this is nowhere near a complete ActionResult. LogRecord has lots of info, add that info.
	result := &rpb.ActionResult{
		ExitCode:  response.GetResult().GetExitCode(),
		StdoutRaw: response.GetStdout(),
		StderrRaw: response.GetStderr(),
		// TODO(b/273407069): this is nowhere near a complete ExecutedActionMetadata. add extra info where siso needs it.
		ExecutionMetadata: &rpb.ExecutedActionMetadata{
			Worker: response.GetExecutionId(),
			// ExecutionStartTimestamp:     timestamppb.New(s),
			// ExecutionCompletedTimestamp: timestamppb.New(e),
		},
	}

	// now := time.Now()
	// files := cmd.Outputs
	// symlinks := result.GetOutputSymlinks()

	// // Unlike reapi, reproxy does not provide the list of outputs.
	// // reproxy handles checking of digest equivalence etc.
	// for _, x := range cmd.Outputs {
	// 	result.OutputFiles = append(result.OutputFiles, &rpb.OutputFile{})
	// }

	// result.OutputSymlinks = symlinks
	// result.OutputDirectories = dirs
	// if err != nil {
	// 	// Even when err was not nil, the outputs were populated to ActionResult for investigation.
	// 	return err
	// }
	// entries := cmd.EntriesFromResult(ctx, cmd.HashFS.DataSource(), result)
	// clog.Infof(ctx, "output entries %d", len(entries))
	// err = cmd.HashFS.Update(ctx, cmd.ExecRoot, entries, now, cmd.CmdHash, action)
	// if err != nil {
	// 	return err
	// }

	// for now, update hashfs as if this was local exec.
	// https://source.chromium.org/chromium/infra/infra/+/main:go/src/infra/build/siso/execute/localexec/localexec.go;l=58-76;drc=f9a8d895ee9b5d51a5d5da0131de75c021b4a212
	// TODO(b/273407069): use the hashes returned by reproxy.
	if cmd.HashFS == nil {
		return nil
	}
	entries, err := cmd.HashFS.LocalEntries(ctx, cmd.ExecRoot, cmd.AllOutputs())
	if err != nil {
		return err
	}
	err = cmd.HashFS.Update(ctx, cmd.ExecRoot, entries, time.Now(), cmd.CmdHash, digest.Digest{})
	if err != nil {
		return err
	}
	if cmd.Depfile != "" {
		cmd.HashFS.Forget(ctx, cmd.ExecRoot, []string{cmd.Depfile})
	}

	// any stdout/stderr is unexpected, write this out and stop if received.
	if len(response.Stdout) > 0 {
		cmd.StdoutWriter().Write(response.Stdout)
	}
	if len(response.Stderr) > 0 {
		cmd.StderrWriter().Write(response.Stderr)
	}
	err = resultErr(response)
	if err != nil {
		return err
	}

	cmd.SetActionResult(result)
	return nil
}

func resultErr(response *ppb.RunResponse) error {
	if response.GetResult() == nil {
		return errors.New("no result")
	}
	if response.GetResult().ExitCode == 0 {
		return nil
	}
	return execute.ExitError{
		ExitCode: int(response.GetResult().GetExitCode()),
	}
}
