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
	dlcCacheDir           = "/var/cache/dlc"
	dlcImage              = "dlc.img"
	dlcLibDir             = "/var/lib/dlcservice/dlc"
	dlcPackage            = "package"
	dlcSlotA              = "dlc_a"
	dlcSlotB              = "dlc_b"
	dlcVerified           = "verified"
	dlcserviceUtil        = "dlcservice_util"
	fetchUngzipConvertCmd = "curl %s | gzip -d | dd of=%s obs=2M"
	partitionNumKernelA   = "2"
	partitionNumKernelB   = "4"
	partitionNumRootA     = "3"
	partitionNumRootB     = "5"
	releaseVersion        = "CHROMEOS_RELEASE_VERSION"
	tmpGsCacheServer      = "http://chromeos6-devserver4:8888/download"
	versionRegex          = "[0-9]+\\.[0-9]+\\.[0-9_]+"
)

var reTargetVersion = regexp.MustCompile(versionRegex)
var reVersion = regexp.MustCompile(releaseVersion + "=(" + versionRegex + ")\n")

type clientInfo struct {
	client   *ssh.Client
	reusable bool
}

// runCmd interprets the given string command in a shell and returns the error if any.
func runCmd(cInfo *clientInfo, cmd string) error {
	s, err := cInfo.client.NewSession()
	if err != nil {
		return err
	}
	defer s.Close()
	err = s.Run(cmd)
	switch err.(type) {
	case *ssh.ExitError, *ssh.ExitMissingError:
		cInfo.reusable = true
	default:
		cInfo.reusable = false
	}
	return err
}

// runCmdOutput interprets the given string command in a shell and returns stdout and error if any.
func runCmdOutput(cInfo *clientInfo, cmd string) (string, error) {
	s, err := cInfo.client.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	b, err := s.Output(cmd)
	switch err.(type) {
	case *ssh.ExitError, *ssh.ExitMissingError:
		cInfo.reusable = true
	default:
		cInfo.reusable = false
	}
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
func stopSystemDaemons(cInfo *clientInfo) error {
	return runCmd(cInfo, "stop ui || true; stop update-engine || true")
}

func getOSVersion(cInfo *clientInfo) (string, error) {
	// Read the /etc/lsb-release file.
	lsbRelease, err := runCmdOutput(cInfo, "cat /etc/lsb-release")
	if err != nil {
		return "", fmt.Errorf("get os version: %s", err)
	}

	// Find the regex match within the /etc/lsb-release file.
	match := reVersion.FindStringSubmatch(lsbRelease)
	if match == nil {
		return "", fmt.Errorf("get os version: %s", err)
	}
	return match[1], nil
}

// getGsCacheURL returns the http URL of GS Cache server appended with imagePath as the path.
func getGsCacheURL(imagePath string) (string, error) {
	gsURL, err := url.Parse(tmpGsCacheServer)
	if err != nil {
		return "", fmt.Errorf("get GS Cache URL: %s", err)
	}
	u, err := url.Parse(imagePath)
	if err != nil {
		return "", fmt.Errorf("get GS Cache URL: %s", err)
	}
	gsURL.Path = path.Join(gsURL.Path, u.Host, u.Path)
	return gsURL.String(), nil
}

type partitionInfo struct {
	kernel string
	root   string
}

// getPartitionsToUpdate returns the next kernel and root partitions to update.
func getPartitionsToUpdate(cInfo *clientInfo) (*partitionInfo, error) {
	// Example 1: "/dev/nvme0n1p3"
	// Example 2: "/dev/sda3"
	curRoot, err := runCmdOutput(cInfo, "rootdev -s")
	if err != nil {
		return nil, fmt.Errorf("get partitions to update: failed to get current root, %s", err)
	}
	curRoot = strings.TrimSpace(curRoot)

	// Example 1: "/dev/nvme0n1"
	// Example 2: "/dev/sda"
	rootDisk, err := runCmdOutput(cInfo, "rootdev -s -d")
	if err != nil {
		return nil, fmt.Errorf("get partitions to update: failed to get root disk, %s", err)
	}
	rootDisk = strings.TrimSpace(rootDisk)

	// Handle /dev/mmcblk0pX, /dev/sdaX, etc style partitions.
	// Example 1: "3"
	// Example 2: "3"
	rootPartNum, err := runCmdOutput(cInfo, fmt.Sprintf(". /usr/share/misc/chromeos-common.sh && get_partition_number %s", curRoot))
	if err != nil {
		return nil, fmt.Errorf("get partitions to update: failed to get root partition numbers, %s", err)
	}
	rootPartNum = strings.TrimSpace(rootPartNum)

	// Example 1: "p3"
	// Example 2: "3"
	rootPartNumWithDelim := strings.TrimPrefix(curRoot, rootDisk)

	// Example 1: "p"
	// Example 2: ""
	rootPartDelim := strings.TrimSuffix(rootPartNumWithDelim, rootPartNum)

	// Determine the next kernel and root.
	var nextRoot, nextKernel string
	rootDiskPartDelim := rootDisk + rootPartDelim
	switch rootPartNum {
	case partitionNumRootA:
		nextRoot = rootDiskPartDelim + partitionNumRootB
		nextKernel = rootDiskPartDelim + partitionNumKernelB
	case partitionNumRootB:
		nextRoot = rootDiskPartDelim + partitionNumRootA
		nextKernel = rootDiskPartDelim + partitionNumKernelA
	default:
		return nil, fmt.Errorf("get partitions to update: unexpected root partition number of %s", rootPartNum)
	}
	return &partitionInfo{
		kernel: nextKernel,
		root:   nextRoot,
	}, nil
}

func provisionKernel(cInfo *clientInfo, kernelArtifactURL, kernPartition string) error {
	return runCmd(cInfo, fmt.Sprintf(fetchUngzipConvertCmd, kernelArtifactURL, kernPartition))
}

func provisionRoot(cInfo *clientInfo, rootArtifactURL, rootPartition string) error {
	return runCmd(cInfo, fmt.Sprintf(fetchUngzipConvertCmd, rootArtifactURL, rootPartition))
}

func provisionStateful(cInfo *clientInfo, statefulArtifactURL string) error {
	const (
		statefulPath           = "/mnt/stateful_partition"
		updateStatefulFilePath = statefulPath + "/.update_available"
	)
	return runCmd(cInfo, strings.Join([]string{
		fmt.Sprintf("rm -rf %[1]s %[2]s/var_new %[2]s/dev_image_new", updateStatefulFilePath, statefulPath),
		fmt.Sprintf("curl %s | tar --ignore-command-error --overwrite --directory=%s -xzf -", statefulArtifactURL, statefulPath),
		fmt.Sprintf("echo -n clobber > %s", updateStatefulFilePath),
	}, " && "))
}

func provisionOS(cInfo *clientInfo, imagePath string, partitions *partitionInfo) []error {
	// TODO(crbug.com/1077056): Use CacheForDut from TLW server for images that
	// need to be fetched. (e.g. kernel, root, stateful, DLCs, etc)
	pathPrefix, err := getGsCacheURL(imagePath)
	if err != nil {
		return []error{err}
	}

	provisionKernelErrCh := make(chan error)
	provisionRootErrCh := make(chan error)
	provisionStatefulErrCh := make(chan error)
	go func() {
		provisionKernelErrCh <- provisionKernel(cInfo, pathPrefix+"/full_dev_part_KERN.bin.gz", partitions.kernel)
	}()
	go func() {
		provisionRootErrCh <- provisionRoot(cInfo, pathPrefix+"/full_dev_part_ROOT.bin.gz", partitions.root)
	}()
	go func() {
		provisionStatefulErrCh <- provisionStateful(cInfo, pathPrefix+"/stateful.tgz")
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

func setNextKernel(cInfo *clientInfo, partitions *partitionInfo) error {
	return runCmd(cInfo, strings.Join([]string{
		"tmpmnt=$(mktemp -d)",
		fmt.Sprintf("mount -o ro %s ${tmpmnt}", partitions.root),
		fmt.Sprintf("${tmpmnt}/postinst %s", partitions.root),
		"umount ${tmpmnt} || true",
		"rmdir ${tmpmnt} || true",
	}, " && "))
}

func rebootDUT(cInfo *clientInfo) error {
	return runCmd(cInfo, "(sleep 2 && reboot) &")
}

func isDLCVerified(cInfo *clientInfo, spec dlcSpec, dlcSlot string) (bool, error) {
	isVerified, err := runCmdOutput(cInfo, fmt.Sprintf("[ -f %s ] && echo -n verified || echo -n missing", path.Join(dlcLibDir, spec.id, dlcSlot, dlcVerified)))
	if err != nil {
		return false, fmt.Errorf("is DLC verified: failed to verify DLC %s, %s", spec.id, err)
	}
	return isVerified == "verified", nil
}

func provisionDLC(cInfo *clientInfo, spec dlcSpec, dlcArtifactURL, dlcOutputDir string) error {
	if err := runCmd(
		cInfo, fmt.Sprintf("mkdir -p %s && curl --output %s %s", dlcOutputDir, path.Join(dlcOutputDir, dlcImage), dlcArtifactURL)); err != nil {
		return fmt.Errorf("provision DLC: failed to provision DLC %s, %s", spec.id, err)
	}
	return nil
}

func provisionDLCs(cInfo *clientInfo, imagePath string, specs []dlcSpec) error {
	// Stop dlcservice daemon in order to not interfere with provisioning DLCs.
	if err := runCmd(cInfo, "stop dlcservice ||true"); err != nil {
		return fmt.Errorf("provision DLCs: failed to stop dlcservice daemon, %s", err)
	}

	// TODO(crbug.com/1077056): Use CacheForDut from TLW server for images that
	// need to be fetched. (e.g. kernel, root, stateful, DLCs, etc)
	pathPrefix, err := getGsCacheURL(imagePath)
	if err != nil {
		return fmt.Errorf("provision DLCs: cannot get GS cache URL, %s", err)
	}

	curRoot, err := runCmdOutput(cInfo, "rootdev -s")
	if err != nil {
		return fmt.Errorf("provision DLCs: failed to get rootdev, %s", err)
	}
	curRoot = strings.TrimSpace(curRoot)

	var dlcSlot string
	switch string(curRoot[len(curRoot)-1]) {
	case partitionNumRootA:
		dlcSlot = dlcSlotA
	case partitionNumRootB:
		dlcSlot = dlcSlotB
	default:
		return fmt.Errorf("provision DLCs: invalid partition number for active root %s", curRoot)
	}

	for _, spec := range specs {
		isVerified, err := isDLCVerified(cInfo, spec, dlcSlot)
		if err != nil {
			return fmt.Errorf("provision DLC: verification failed, %s", err)
		}
		// Skip provisioning the DLC if already verified.
		if isVerified {
			continue
		}
		if err := provisionDLC(
			cInfo, spec,
			path.Join(pathPrefix, "dlc", spec.id, dlcPackage, dlcImage),
			path.Join(dlcCacheDir, spec.id, dlcPackage, dlcSlot)); err != nil {
			return fmt.Errorf("provision DLCs: %s", err)
		}
	}

	if err := runCmd(cInfo, "start dlcservice"); err != nil {
		return fmt.Errorf("provision DLCs: failed to start dlcservice daemon, %s", err)
	}

	// Slight delay for dlcservice to register with DBus.
	time.Sleep(500 * time.Millisecond)
	for _, spec := range specs {
		if err := runCmd(cInfo, fmt.Sprintf("%s --install --id=%s", dlcserviceUtil, spec.id)); err != nil {
			return fmt.Errorf("provision DLCs: failed to complete provision for DLC %s, %s", spec.id, err)
		}
	}

	return nil
}

// parseImagePathOneOf on successfully parsing Image path oneof returns the path.
func parseImagePathOneOf(req *tls.ProvisionRequest) (string, error) {
	// Verify the incoming request path oneof is valid.
	switch req.GetImage().GetPathOneof().(type) {
	// Requests with gs_path_prefix are in the formats:
	// gs://chromeosreleases/canary-channel/eve/13388.0.0
	// gs://chromeos-image-archive/eve-release/R86-13388.0.0
	case *tls.ProvisionRequest_ChromeOSImage_GsPathPrefix:
		return req.GetImage().GetGsPathPrefix(), nil
	default:
		return "", errors.New("parse image path oneof: unsupported ImagePathOneof in ProvisionRequest")
	}
}

type dlcSpec struct {
	id string
}

// parseDLCSpecs converts the DLCSpecs in req to a slice of dlcSpec.
func parseDLCSpecs(req *tls.ProvisionRequest) []dlcSpec {
	var specs []dlcSpec
	for _, spec := range req.GetDlcSpecs() {
		specs = append(specs, dlcSpec{
			id: spec.GetId(),
		})
	}
	return specs
}

// getTargetVersion returns the Chrome OS version in the format xxx.yy.z
// Acceptable formats include xxx.yy.z in the path of imagePath
func getTargetVersion(imagePath string) (string, error) {
	u, uErr := url.Parse(imagePath)
	if uErr != nil {
		return "", uErr
	}
	_, version := path.Split(u.Path)
	match := reTargetVersion.FindStringSubmatch(version)
	if match == nil {
		return "", fmt.Errorf("no cros version found in %s", imagePath)
	}
	return match[0], nil
}

func (s *server) provision(req *tls.ProvisionRequest, op *longrunning.Operation) {
	// Set a timeout for provisioning.
	// TODO(kimjae): Tie the context with timeout to op.
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()

	// Always sets the op to done and update the Operation with lroMgr.
	defer func() {
		op.Done = true
		if err := s.lroMgr.update(op); err != nil {
			log.Printf("%s", err)
		}
	}()

	// Verify that the DUT is reachable.
	addr, err := s.getSSHAddr(ctx, req.GetName())
	if err != nil {
		op.Result = newOperationError(
			codes.FailedPrecondition,
			fmt.Sprintf("provision: DUT SSH address unattainable prior to provisioning, %s", err),
			tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
		return
	}

	cInfo := &clientInfo{}
	// Retry once, in case we get a bad SSH client out of the pool.
	for i := 0; i < 2; i++ {
		cInfo.client, err = s.clientPool.Get(addr)
		if err != nil {
			op.Result = newOperationError(
				codes.FailedPrecondition,
				fmt.Sprintf("provision: DUT unreachable prior to provisioning, %s", err),
				tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
			return
		}
		session, err := cInfo.client.NewSession()
		if err != nil {
			// This client is probably bad, so close and stop using it.
			go cInfo.client.Close()
			continue
		}
		session.Close()
		break
	}
	defer func() {
		if cInfo.client == nil {
			return
		}
		if cInfo.reusable {
			s.clientPool.Put(addr, cInfo.client)
		} else {
			go cInfo.client.Close()
		}
	}()

	// Provision the OS.
	select {
	case <-ctx.Done():
		op.Result = newOperationError(
			codes.DeadlineExceeded,
			"provision: timed out before provisioning OS",
			tls.ProvisionResponse_REASON_PROVISIONING_TIMEDOUT)
		return
	default:
	}
	imagePath, err := parseImagePathOneOf(req)
	if err != nil {
		op.Result = newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provision: unsupported ProvisionRequest_ChromeOSImage_PathOneof in request, %s", err),
			tls.ProvisionResponse_REASON_INVALID_REQUEST)
		return
	}

	// Get the target OS version.
	targetVersion, err := getTargetVersion(imagePath)
	if err != nil {
		op.Result = newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provision: bad ProvisionRequest_ChromeOSImage_GsPathPrefix in request, %s", err),
			tls.ProvisionResponse_REASON_INVALID_REQUEST)
		return
	}

	// Get the current OS version.
	version, err := getOSVersion(cInfo)
	if err != nil {
		op.Result = newOperationError(
			codes.Aborted,
			fmt.Sprintf("provision: failed to get the OS version from DUT, %s", err),
			tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return
	}

	// Only provision the OS if the DUT is not on the requested version.
	if version != targetVersion {
		// Get the kernel and root partitions to update.
		partitions, err := getPartitionsToUpdate(cInfo)
		if err != nil {
			op.Result = newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to get kernel and root partitions to update, %s", err),
				tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
			return
		}
		if err := stopSystemDaemons(cInfo); err != nil {
			op.Result = newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to stop system daemons, %s", err),
				tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
			return
		}
		if errs := provisionOS(cInfo, imagePath, partitions); len(errs) > 0 {
			op.Result = newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to provision the OS, %s", errs),
				tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
			return
		}
		if err := setNextKernel(cInfo, partitions); err != nil {
			op.Result = newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to set next kernel, %s", err),
				tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
			return
		}
		if err := rebootDUT(cInfo); err != nil {
			op.Result = newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed reboot DUT, %s", err),
				tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
			return
		}
		// After a reboot, need new client connection.
		go cInfo.client.Close()
		for i := 0; i < 300; i++ {
			select {
			case <-ctx.Done():
				op.Result = newOperationError(
					codes.DeadlineExceeded,
					"provision: timed out after provisioning OS waiting for reboot",
					tls.ProvisionResponse_REASON_PROVISIONING_TIMEDOUT)
				return
			default:
			}
			cInfo.client, err = s.clientPool.Get(addr)
			if err != nil {
				// Try to reconnect again after a delay.
				time.Sleep(time.Second)
				continue
			}
			session, err := cInfo.client.NewSession()
			if err != nil {
				// Try to reconnect again after a delay.
				time.Sleep(time.Second)
				continue
			}
			session.Close()
			break
		}
		if cInfo.client == nil {
			op.Result = newOperationError(
				codes.FailedPrecondition,
				fmt.Sprintf("provision: DUT unreachable after provisioning, %s", err),
				tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
			return
		}
	}

	// Provision DLCs.
	dlcSpecs := parseDLCSpecs(req)
	if len(dlcSpecs) > 0 {
		if err := provisionDLCs(cInfo, imagePath, dlcSpecs); err != nil {
			op.Result = newOperationError(
				codes.Aborted,
				fmt.Sprintf("provision: failed to provision the DLCs, %s", err),
				tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
			return
		}
	}
}
