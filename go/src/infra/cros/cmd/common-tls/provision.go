// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/any"
	"github.com/pkg/errors"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"golang.org/x/crypto/ssh"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

const (
	versionRegex = "[0-9]+\\.[0-9]+\\.[0-9_]+"
)

// runCmd runs a given command and returns the error in the channel.
func runCmd(c *ssh.Client, cmd ...string) error {
	s, err := c.NewSession()
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.Run(strings.Join(cmd, " ")); err != nil {
		return err
	}
	return nil
}

// runCmdOutput runs a given command and returns the stdout.
func runCmdOutput(c *ssh.Client, cmd ...string) (string, error) {
	s, err := c.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	b, err := s.Output(strings.Join(cmd, " "))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// newOperationResponse is a helper in creating Operation_Response and marshals ProvisionResponse.
func newOperationResponse() *longrunning.Operation_Response {
	a, _ := ptypes.MarshalAny(&tls.ProvisionResponse{})
	return &longrunning.Operation_Response{
		Response: a,
	}
}

// newOperationError is a helper in creating Operation_Error and marshals ErrorInfo.
func newOperationError(c codes.Code, msg string, reason tls.ProvisionResponse_Reason) *longrunning.Operation_Error {
	errInfo := &errdetails.ErrorInfo{
		Reason: reason.String(),
	}
	a, _ := ptypes.MarshalAny(errInfo)
	return &longrunning.Operation_Error{
		Error: &longrunning.Status{
			Code:    int32(c),
			Message: msg,
			Details: []*any.Any{a},
		},
	}
}

// stopSystemDaemon stops system daemons than can interfere with provisioning.
func stopSystemDaemons(c *ssh.Client) error {
	return runCmd(c, "stop", "ui", "||", "true", ";", "stop", "update-engine", "||", "true")
}

func getOSVersion(c *ssh.Client) (string, error) {
	const releaseVersion = "CHROMEOS_RELEASE_VERSION"
	re := regexp.MustCompile(fmt.Sprintf("%s=(%s)?\n", releaseVersion, versionRegex))

	// Read the /etc/lsb-release file.
	lsbRelease, err := runCmdOutput(c, "cat", "/etc/lsb-release")
	if err != nil {
		return "", errors.Wrap(err, "failed to read lsb-release")
	}

	// Find the regex match within the /etc/lsb-release file.
	match := re.FindStringSubmatch(lsbRelease)
	if match == nil {
		return "", fmt.Errorf("missing %s in lsb-release", releaseVersion)
	}
	return match[1], nil
}

// getGsCacheURL returns the http URL of GS Cache server appended with pathOneOf as the path..
func getGsCacheURL(pathOneOf string) (string, error) {
	tmpGsCacheServer := "http://chromeos6-devserver4:8888/download"
	gsURL, gsURLErr := url.Parse(tmpGsCacheServer)
	if gsURLErr != nil {
		return "", gsURLErr
	}
	u, uErr := url.Parse(pathOneOf)
	if uErr != nil {
		return "", uErr
	}
	gsURL.Path = path.Join(gsURL.Path, u.Host, u.Path)
	return gsURL.String(), nil
}

type partitionInfo struct {
	Kernel string
	Root   string
}

// getPartitionsToUpdate returns the next kernel and root partitions to update.
func getPartitionsToUpdate(c *ssh.Client) (*partitionInfo, error) {
	// Example 1: "/dev/nvme0n1p3"
	// Example 2: "/dev/sda3"
	curRoot, err := runCmdOutput(c, "rootdev", "-s")
	if err != nil {
		return nil, err
	}
	curRoot = strings.TrimSpace(curRoot)

	// Example 1: "/dev/nvme0n1"
	// Example 2: "/dev/sda"
	rootDisk, err := runCmdOutput(c, "rootdev", "-s", "-d")
	if err != nil {
		return nil, err
	}
	rootDisk = strings.TrimSpace(rootDisk)

	// Handle /dev/mmcblk0pX, /dev/sdaX, etc style partitions.
	// Example 1: "3"
	// Example 2: "3"
	rootPartNum, err := runCmdOutput(c, ".", "/usr/share/misc/chromeos-common.sh", "&&", "get_partition_number", curRoot)
	if err != nil {
		return nil, err
	}
	rootPartNum = strings.TrimSpace(rootPartNum)

	// Example 1: "p3"
	// Example 2: "3"
	rootPartNumWithDelim := strings.TrimPrefix(curRoot, rootDisk)

	// Example 1: "p"
	// Example 2: ""
	rootPartDelim := strings.TrimSuffix(rootPartNumWithDelim, rootPartNum)

	// Read in the PARTITION_NUM_[ROOT|KERN]_[A|B] variables.
	var partNumRootA, partNumRootB, partNumKernelA, partNumKernelB string
	for _, pr := range []struct {
		Env string
		To  *string
	}{
		{"PARTITION_NUM_ROOT_A", &partNumRootA},
		{"PARTITION_NUM_ROOT_B", &partNumRootB},
		{"PARTITION_NUM_KERN_A", &partNumKernelA},
		{"PARTITION_NUM_KERN_B", &partNumKernelB},
	} {
		*pr.To, err = runCmdOutput(c, ".", "/usr/sbin/write_gpt.sh && load_base_vars", "&&", "echo", "-n", fmt.Sprintf("$%s", pr.Env))
		if err != nil {
			return nil, err
		}
	}

	// Determine the next kernel and root.
	var nextRoot, nextKernel string
	rootDiskPartDelim := rootDisk + rootPartDelim
	switch rootPartNum {
	case partNumRootA:
		nextRoot = rootDiskPartDelim + partNumRootB
		nextKernel = rootDiskPartDelim + partNumKernelB
	case partNumRootB:
		nextRoot = rootDiskPartDelim + partNumRootA
		nextKernel = rootDiskPartDelim + partNumKernelA
	default:
		return nil, fmt.Errorf("unexpected root partition number of %s", rootPartNum)
	}
	return &partitionInfo{
		Kernel: nextKernel,
		Root:   nextRoot,
	}, nil
}

func provisionKernel(c *ssh.Client, kernelArtifactURL, kernPartition string) error {
	return runCmd(c,
		"curl", kernelArtifactURL, "|",
		"gzip", "-d", "|",
		"dd", "of="+kernPartition, "obs=2M")
}

func provisionRoot(c *ssh.Client, rootArtifactURL, rootPartition string) error {
	return runCmd(c,
		"curl", rootArtifactURL, "|",
		"gzip", "-d", "|",
		"dd", "of="+rootPartition, "obs=2M")
}

func provisionStateful(c *ssh.Client, statefulArtifactURL string) error {
	const (
		statefulPath           = "/mnt/stateful_partition"
		updateStatefulFilePath = statefulPath + "/.update_available"
	)
	return runCmd(c,
		"rm", "-rf", updateStatefulFilePath, statefulPath+"/var_new", statefulPath+"/dev_image_new", "&&",
		"curl", statefulArtifactURL, "|", "tar", "--ignore-command-error", "--overwrite", "--directory="+statefulPath, "-xzf", "-", "&&",
		"echo", "-n", "clobber", ">", updateStatefulFilePath)
}

func provisionOS(c *ssh.Client, pathOneOf string, partitions *partitionInfo) []error {
	// TODO(crbug.com/1077056): Use CacheForDut from TLW server for images that
	// need to be fetched. (e.g. kernel, root, stateful, DLCs, etc)
	pathPrefix, err := getGsCacheURL(pathOneOf)
	if err != nil {
		return []error{err}
	}

	provisionKernelErrCh := make(chan error)
	provisionRootErrCh := make(chan error)
	provisionStatefulErrCh := make(chan error)
	go func() {
		provisionKernelErrCh <- provisionKernel(c, pathPrefix+"/full_dev_part_KERN.bin.gz", partitions.Kernel)
	}()
	go func() {
		provisionRootErrCh <- provisionRoot(c, pathPrefix+"/full_dev_part_ROOT.bin.gz", partitions.Root)
	}()
	go func() {
		provisionStatefulErrCh <- provisionStateful(c, pathPrefix+"/stateful.tgz")
	}()

	var provisionErrs []error
	if err := <-provisionKernelErrCh; err != nil {
		provisionErrs = append(provisionErrs, err)
	}
	if err := <-provisionRootErrCh; err != nil {
		provisionErrs = append(provisionErrs, err)
	}
	if err := <-provisionStatefulErrCh; err != nil {
		provisionErrs = append(provisionErrs, err)
	}
	return provisionErrs
}

func setNextKernel(c *ssh.Client, partitions *partitionInfo) error {
	return runCmd(c,
		"tmpmnt=$(mktemp -d)", "&&",
		"mount", "-o", "ro", partitions.Root, "${tmpmnt}", "&&",
		"${tmpmnt}/postinst", partitions.Root, "&&",
		"umount", "${tmpmnt}", "||", "true", "&&",
		"rmdir", "${tmpmnt}", "||", "true")
}

func rebootDUT(c *ssh.Client) error {
	return runCmd(c, "(", "sleep", "2", "&&", "reboot", ")", "&")
}

func verifyDUT(c *ssh.Client) error {
	// Verify that the DUT is reachable after provisioning.
	for i := 0; i < 20; i++ {
		session, err := c.NewSession()
		if err != nil {
			// Try to reconnect again after a delay.
			<-time.After(time.Second)
			continue
		}
		session.Close()
		return nil
	}
	return errors.New("max try reached, DUT is unreachable")
}

// parseImagePathOneOf return nil for *longrunning.Operation_Error on successfully parsing Image path oneof
// and returns the path.
func parseImagePathOneOf(req *tls.ProvisionRequest) (string, *longrunning.Operation_Error) {
	// Verify the incoming request path oneof is valid.
	switch req.GetImage().GetPathOneof().(type) {
	// Requests with gs_path_prefix are in the formats:
	// gs://chromeosreleases/canary-channel/eve/13388.0.0
	// gs://chromeos-image-archive/eve-release/R86-13388.0.0
	case *tls.ProvisionRequest_ChromeOSImage_GsPathPrefix:
		return req.GetImage().GetGsPathPrefix(), nil
	default:
		return "", newOperationError(
			codes.InvalidArgument,
			"Unsupported isProvisionRequest_ChromeOSImage_PathOneof in request",
			tls.ProvisionResponse_REASON_INVALID_REQUEST)
	}
}

// getTargetVersion returns the Chrome OS version in the format xxx.yy.z
// Acceptable formats include xxx.yy.z in the path of pathOneOf
func getTargetVersion(pathOneOf string) (string, error) {
	re := regexp.MustCompile(versionRegex)
	u, uErr := url.Parse(pathOneOf)
	if uErr != nil {
		return "", uErr
	}
	_, version := path.Split(u.Path)
	match := re.FindStringSubmatch(version)
	if match == nil {
		return "", fmt.Errorf("no cros version found in %s", pathOneOf)
	}
	return match[0], nil
}

type job struct {
	Name string
	Func func() *longrunning.Operation_Error
}

func getProvisionOSJobs(c *ssh.Client, req *tls.ProvisionRequest) ([]job, *longrunning.Operation_Error) {
	pathOneOf, opResult := parseImagePathOneOf(req)
	if opResult != nil {
		return nil, opResult
	}

	// Get the target OS version.
	targetVersion, err := getTargetVersion(pathOneOf)
	if err != nil {
		return nil, newOperationError(
			codes.InvalidArgument,
			"Bad ProvisionRequest_ChromeOSImage_GsPathPrefix in request",
			tls.ProvisionResponse_REASON_INVALID_REQUEST)
	}

	// Get the current OS version.
	version, err := getOSVersion(c)
	if err != nil {
		return nil, newOperationError(
			codes.Aborted,
			"Failed to get the OS version from DUT",
			tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
	}

	// Don't provision the OS if the DUT is not on the requested version.
	if version == targetVersion {
		return []job{}, nil
	}

	// Get the kernel and root partitions to update.
	partitions, err := getPartitionsToUpdate(c)
	if err != nil {
		return nil, newOperationError(
			codes.Aborted,
			"Failed to get kernel and root partitions to update",
			tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
	}

	return []job{
		{
			Name: "StopSystemDaemons",
			Func: func() *longrunning.Operation_Error {
				if stopSystemDaemons(c) != nil {
					return newOperationError(
						codes.Aborted,
						"Failed to stop system daemons",
						tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				}
				return nil
			},
		},
		{
			Name: "ProvisionOS",
			Func: func() *longrunning.Operation_Error {
				if len(provisionOS(c, pathOneOf, partitions)) > 0 {
					return newOperationError(
						codes.Aborted,
						"Failed to provision the OS",
						tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				}
				return nil
			},
		},
		{
			Name: "SetNextKernel",
			Func: func() *longrunning.Operation_Error {
				if setNextKernel(c, partitions) != nil {
					return newOperationError(
						codes.Aborted,
						"Failed to set next kernel",
						tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				}
				return nil
			},
		},
		{
			Name: "RebootDUT",
			Func: func() *longrunning.Operation_Error {
				if rebootDUT(c) != nil {
					return newOperationError(
						codes.Aborted,
						"Failed reboot DUT",
						tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				}
				return nil
			},
		},
		{
			Name: "VerifyDUT",
			Func: func() *longrunning.Operation_Error {
				if verifyDUT(c) != nil {
					return newOperationError(
						codes.Aborted,
						"DUT unreachable after provisioning",
						tls.ProvisionResponse_REASON_DUT_UNREACHABLE_POST_PROVISION)
				}
				return nil
			},
		}}, nil
}

func (s *server) provision(req *tls.ProvisionRequest, op longrunning.Operation) {
	// Set a timeout for provisioning.
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	// Always sets the op to done and update the Operation with lroMgr.
	defer func() {
		op.Done = true
		if err := s.lroMgr.update(&op); err != nil {
			log.Printf("%s", err)
		}
	}()

	// Verify that the DUT is reachable.
	addr, err := s.getSSHAddr(ctx, req.GetName())
	if err != nil {
		op.Result = newOperationError(
			codes.FailedPrecondition,
			"DUT SSH address unattainable prior to provisioning",
			tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
		return
	}

	var c *ssh.Client
	clientOk := false
	// Retry once, in case we get a bad SSH client out of the pool.
	for i := 0; i < 2; i++ {
		c, err = s.clientPool.Get(addr)
		if err != nil {
			op.Result = newOperationError(
				codes.FailedPrecondition,
				"DUT unreachable prior to provisioning",
				tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
			return
		}
		session, err := c.NewSession()
		if err != nil {
			// This client is probably bad, so close and stop using it.
			go c.Close()
			continue
		}
		session.Close()
		break
	}
	defer func() {
		if c == nil {
			return
		}
		if clientOk {
			s.clientPool.Put(addr, c)
		} else {
			go c.Close()
		}
	}()

	var pipeline []job

	// Add jobs to provision the OS.
	provisionOSJobs, opResult := getProvisionOSJobs(c, req)
	if opResult != nil {
		op.Result = opResult
		return
	}
	pipeline = append(pipeline, provisionOSJobs...)

	// TODO(crbug.com/1077056): Provision DLCs.

	pipelineIdx := 0
	pipelineCh := make(chan error)
	// Start the first in the pipeline of tasks.
	go func() {
		pipelineCh <- nil
	}()

	for {
		select {
		case <-ctx.Done():
			// Wait for the latest running in pipeline to complete.
			select {
			case <-pipelineCh:
				break
			}
			op.Result = newOperationError(
				codes.DeadlineExceeded,
				"Provisioning timed out",
				tls.ProvisionResponse_REASON_PROVISIONING_TIMEDOUT)
			return
		case <-pipelineCh:
			// Check if the pipeline is exhausted.
			if pipelineIdx == len(pipeline) {
				op.Result = newOperationResponse()
				return
			}
			job := pipeline[pipelineIdx]
			if result := job.Func(); result != nil {
				op.Result = result
				return
			}
			go func() {
				pipelineCh <- nil
				pipelineIdx++
			}()
		}
	}
}
