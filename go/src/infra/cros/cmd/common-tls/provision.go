// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/any"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"golang.org/x/crypto/ssh"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

const (
	versionRegex = `[0-9]+\.[0-9]+\.[0-9_]+`
)

var rePartitionNumber = regexp.MustCompile(".*([0-9]+)")
var reTargetVersion = regexp.MustCompile(versionRegex)
var reVersion = regexp.MustCompile("CHROMEOS_RELEASE_VERSION=(" + versionRegex + ")\n")

// runCmd interprets the given string command in a shell and returns the error if any.
func runCmd(c *client, cmd string) error {
	s, err := c.NewSession()
	if err != nil {
		return err
	}
	defer s.Close()
	err = s.Run(cmd)
	switch err.(type) {
	case *ssh.ExitError, *ssh.ExitMissingError:
		c.knownGood = true
	default:
		c.knownGood = false
	}
	return err
}

// runCmdOutput interprets the given string command in a shell and returns stdout and error if any.
func runCmdOutput(c *client, cmd string) (string, error) {
	s, err := c.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	b, err := s.Output(cmd)
	switch err.(type) {
	case *ssh.ExitError, *ssh.ExitMissingError:
		c.knownGood = true
	default:
		c.knownGood = false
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
func stopSystemDaemons(c *client) error {
	return runCmd(c, "stop ui || true; stop update-engine || true")
}

func getOSVersion(c *client) (string, error) {
	// Read the /etc/lsb-release file.
	lsbRelease, err := runCmdOutput(c, "cat /etc/lsb-release")
	if err != nil {
		return "", fmt.Errorf("get os version: %s", err)
	}

	// Find the os version within the /etc/lsb-release file.
	match := reVersion.FindStringSubmatch(lsbRelease)
	if match == nil {
		return "", fmt.Errorf("get os version: %s", err)
	}
	return match[1], nil
}

// getGsCacheURL returns the http URL of GS Cache server appended with imagePath as the path.
func getGsCacheURL(imagePath string) (string, error) {
	gsURL, err := url.Parse("http://chromeos6-devserver4:8888/download")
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

// rootDev holds root device related information.
type rootDev struct {
	disk      string
	partDelim string
	partNum   string
}

func getRootDev(c *client) (rootDev, error) {
	var r rootDev
	// Example 1: "/dev/nvme0n1p3"
	// Example 2: "/dev/sda3"
	curRoot, err := runCmdOutput(c, "rootdev -s")
	if err != nil {
		return r, fmt.Errorf("get root device: failed to get current root, %s", err)
	}
	curRoot = strings.TrimSpace(curRoot)

	// Example 1: "/dev/nvme0n1"
	// Example 2: "/dev/sda"
	rootDisk, err := runCmdOutput(c, "rootdev -s -d")
	if err != nil {
		return r, fmt.Errorf("get root device: failed to get root disk, %s", err)
	}
	r.disk = strings.TrimSpace(rootDisk)

	// Handle /dev/mmcblk0pX, /dev/sdaX, etc style partitions.
	// Example 1: "3"
	// Example 2: "3"
	match := rePartitionNumber.FindStringSubmatch(curRoot)
	if match == nil {
		return r, fmt.Errorf("get root device: failed to match partition number from %s", curRoot)
	}
	r.partNum = match[1]

	// Example 1: "p3"
	// Example 2: "3"
	rootPartNumWithDelim := strings.TrimPrefix(curRoot, r.disk)

	// Example 1: "p"
	// Example 2: ""
	r.partDelim = strings.TrimSuffix(rootPartNumWithDelim, r.partNum)

	return r, nil
}

const (
	partitionNumKernelA = "2"
	partitionNumKernelB = "4"
	partitionNumRootA   = "3"
	partitionNumRootB   = "5"
)

type partitionInfo struct {
	// The kernel device partition (e.g. /dev/nvme0n1p2).
	kernel string
	// The root device partition (e.g. /dev/nvme0n1p3).
	root string
}

// getPartitionsToUpdate returns the next kernel and root partitions to update.
func getPartitionsToUpdate(c *client) (partitionInfo, error) {
	var partInfo partitionInfo
	r, err := getRootDev(c)
	if err != nil {
		return partInfo, fmt.Errorf("get partitions to update: failed to get root device, %s", err)
	}

	// Determine the next kernel and root.
	rootDiskPartDelim := r.disk + r.partDelim
	switch r.partNum {
	case partitionNumRootA:
		partInfo.kernel = rootDiskPartDelim + partitionNumKernelB
		partInfo.root = rootDiskPartDelim + partitionNumRootB
	case partitionNumRootB:
		partInfo.kernel = rootDiskPartDelim + partitionNumKernelA
		partInfo.root = rootDiskPartDelim + partitionNumRootA
	default:
		return partInfo, fmt.Errorf("get partitions to update: unexpected root partition number of %s", r.partNum)
	}
	return partInfo, nil
}

const (
	fetchUngzipConvertCmd = "curl %s | gzip -d | dd of=%s obs=2M"
)

// installKernel updates kernelPartition on disk with a given gzip compressed partition URL.
func installKernel(c *client, kernelArtifactURL, kernPartition string) error {
	return runCmd(c, fmt.Sprintf(fetchUngzipConvertCmd, kernelArtifactURL, kernPartition))
}

// installRoot updates rootPartition on disk with a given gzip compressed partition URL.
func installRoot(c *client, rootArtifactURL, rootPartition string) error {
	return runCmd(c, fmt.Sprintf(fetchUngzipConvertCmd, rootArtifactURL, rootPartition))
}

// installStateful performs a stateful update using a specified stateful.tgz URL.
func installStateful(c *client, statefulArtifactURL string) error {
	const (
		statefulPath           = "/mnt/stateful_partition"
		updateStatefulFilePath = statefulPath + "/.update_available"
	)
	return runCmd(c, strings.Join([]string{
		fmt.Sprintf("rm -rf %[1]s %[2]s/var_new %[2]s/dev_image_new", updateStatefulFilePath, statefulPath),
		fmt.Sprintf("curl %s | tar --ignore-command-error --overwrite --directory=%s -xzf -", statefulArtifactURL, statefulPath),
		fmt.Sprintf("echo -n clobber > %s", updateStatefulFilePath),
	}, " && "))
}

func installPartitions(c *client, imagePath string, partitions partitionInfo) []error {
	// TODO(crbug.com/1077056): Use CacheForDut from TLW server for images that
	// need to be fetched. (e.g. kernel, root, stateful, DLCs, etc)
	pathPrefix, err := getGsCacheURL(imagePath)
	if err != nil {
		return []error{err}
	}

	kernelErr := make(chan error)
	rootErr := make(chan error)
	statefulErr := make(chan error)
	go func() {
		kernelErr <- installKernel(c, pathPrefix+"/full_dev_part_KERN.bin.gz", partitions.kernel)
	}()
	go func() {
		rootErr <- installRoot(c, pathPrefix+"/full_dev_part_ROOT.bin.gz", partitions.root)
	}()
	go func() {
		statefulErr <- installStateful(c, pathPrefix+"/stateful.tgz")
	}()

	var provisionErrs []error
	if err := <-kernelErr; err != nil {
		provisionErrs = append(provisionErrs, err)
	}
	if err := <-rootErr; err != nil {
		provisionErrs = append(provisionErrs, err)
	}
	if err := <-statefulErr; err != nil {
		provisionErrs = append(provisionErrs, err)
	}
	return provisionErrs
}

func postInstall(c *client, partitions partitionInfo) error {
	return runCmd(c, strings.Join([]string{
		"tmpmnt=$(mktemp -d)",
		fmt.Sprintf("mount -o ro %s ${tmpmnt}", partitions.root),
		fmt.Sprintf("${tmpmnt}/postinst %s", partitions.root),
		"{ umount ${tmpmnt} || true; }",
		"{ rmdir ${tmpmnt} || true; }",
	}, " && "))
}

func rebootDUT(c *client) error {
	// Reboot in the background, giving time for the ssh invocation to cleanly terminate.
	return runCmd(c, "(sleep 2 && reboot) &")
}

// provisionOS will provision the OS, but on failure it will set op.Result to longrunning.Operation_Error
// and return the same error message
func provisionOS(c *client, op *longrunning.Operation, imagePath string) error {
	partitions, err := getPartitionsToUpdate(c)
	if err != nil {
		errMsg := fmt.Sprintf("provisionOS: failed to get kernel and root partitions to update, %s", err)
		op.Result = newOperationError(codes.Aborted, errMsg, tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return errors.New(errMsg)
	}
	if err := stopSystemDaemons(c); err != nil {
		errMsg := fmt.Sprintf("provisionOS: failed to stop system daemons, %s", err)
		op.Result = newOperationError(codes.Aborted, errMsg, tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return errors.New(errMsg)
	}
	if errs := installPartitions(c, imagePath, partitions); len(errs) > 0 {
		errMsg := fmt.Sprintf("provisionOS: failed to provision the OS, %s", errs)
		op.Result = newOperationError(codes.Aborted, errMsg, tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return errors.New(errMsg)
	}
	if err := postInstall(c, partitions); err != nil {
		errMsg := fmt.Sprintf("provisionOS: failed to set next kernel, %s", err)
		op.Result = newOperationError(codes.Aborted, errMsg, tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return errors.New(errMsg)
	}
	if err := rebootDUT(c); err != nil {
		errMsg := fmt.Sprintf("provisionOS: failed reboot DUT, %s", err)
		op.Result = newOperationError(codes.Aborted, errMsg, tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return errors.New(errMsg)
	}
	return nil
}

const (
	dlcCacheDir    = "/var/cache/dlc"
	dlcImage       = "dlc.img"
	dlcLibDir      = "/var/lib/dlcservice/dlc"
	dlcPackage     = "package"
	dlcSlotA       = "dlc_a"
	dlcSlotB       = "dlc_b"
	dlcVerified    = "verified"
	dlcserviceUtil = "dlcservice_util"
)

func isDLCVerified(c *client, spec *tls.ProvisionRequest_DLCSpec, dlcSlot string) (bool, error) {
	dlcID := spec.GetId()
	isVerified, err := runCmdOutput(c, fmt.Sprintf("[ -f %s ] && echo -n verified || echo -n missing", path.Join(dlcLibDir, dlcID, dlcSlot, dlcVerified)))
	if err != nil {
		return false, fmt.Errorf("is DLC verified: failed to verify DLC %s, %s", dlcID, err)
	}
	return isVerified == "verified", nil
}

func installDLC(c *client, spec *tls.ProvisionRequest_DLCSpec, dlcArtifactURL, dlcOutputDir string) error {
	err := runCmd(c, fmt.Sprintf("mkdir -p %s && curl --output %s %s", dlcOutputDir, path.Join(dlcOutputDir, dlcImage), dlcArtifactURL))
	if err != nil {
		return fmt.Errorf("provision DLC: failed to provision DLC %s, %s", spec.GetId(), err)
	}
	return nil
}

func getCurrentDLCSlot(c *client) (string, error) {
	curRoot, err := runCmdOutput(c, "rootdev -s")
	if err != nil {
		return "", fmt.Errorf("get current DLC slot: failed to get rootdev, %s", err)
	}
	curRoot = strings.TrimSpace(curRoot)

	switch string(curRoot[len(curRoot)-1]) {
	case partitionNumRootA:
		return dlcSlotA, nil
	case partitionNumRootB:
		return dlcSlotB, nil
	default:
		return "", fmt.Errorf("get current DLC slot: invalid partition number for active root %s", curRoot)
	}
}

func provisionDLCs(c *client, imagePath string, specs []*tls.ProvisionRequest_DLCSpec) error {
	// Stop dlcservice daemon in order to not interfere with provisioning DLCs.
	if err := runCmd(c, "stop dlcservice || true"); err != nil {
		return fmt.Errorf("provision DLCs: failed to stop dlcservice daemon, %s", err)
	}

	// TODO(crbug.com/1077056): Use CacheForDut from TLW server for images that
	// need to be fetched. (e.g. kernel, root, stateful, DLCs, etc)
	pathPrefix, err := getGsCacheURL(imagePath)
	if err != nil {
		return fmt.Errorf("provision DLCs: cannot get GS cache URL, %s", err)
	}

	dlcSlot, err := getCurrentDLCSlot(c)
	if err != nil {
		return fmt.Errorf("provision DLCs: failed to get curent DLC slot, %s", err)
	}

	for _, spec := range specs {
		isVerified, err := isDLCVerified(c, spec, dlcSlot)
		if err != nil {
			return fmt.Errorf("provision DLCs: verification failed, %s", err)
		}
		// Skip provisioning the DLC if already verified.
		if isVerified {
			continue
		}
		dlcID := spec.GetId()
		dlcArtifactURL := path.Join(pathPrefix, "dlc", dlcID, dlcPackage, dlcImage)
		dlcOutputDir := path.Join(dlcCacheDir, dlcID, dlcPackage, dlcSlot)
		if err := installDLC(c, spec, dlcArtifactURL, dlcOutputDir); err != nil {
			return fmt.Errorf("provision DLCs: %s", err)
		}
	}

	if err := runCmd(c, "start dlcservice"); err != nil {
		return fmt.Errorf("provision DLCs: failed to start dlcservice daemon, %s", err)
	}

	// Slight delay for dlcservice to register with DBus.
	time.Sleep(500 * time.Millisecond)
	for _, spec := range specs {
		dlcID := spec.GetId()
		if err := runCmd(c, fmt.Sprintf("%s --install --id=%s", dlcserviceUtil, dlcID)); err != nil {
			return fmt.Errorf("provision DLCs: failed to complete provision for DLC %s, %s", dlcID, err)
		}
	}

	return nil
}

// parseImagePath on successfully parsing Image path oneof returns the path.
func parseImagePath(req *tls.ProvisionRequest) (string, error) {
	// Verify the incoming request path oneof is valid.
	switch t := req.GetImage().GetPathOneof().(type) {
	// Requests with gs_path_prefix are in the formats:
	// gs://chromeosreleases/canary-channel/eve/13388.0.0
	// gs://chromeos-image-archive/eve-release/R86-13388.0.0
	case *tls.ProvisionRequest_ChromeOSImage_GsPathPrefix:
		return req.GetImage().GetGsPathPrefix(), nil
	default:
		return "", fmt.Errorf("parse image path oneof: unsupported ImagePathOneof in ProvisionRequest, %T", t)
	}
}

// parseTargetVersion returns the Chrome OS version in the format xxx.yy.z
// Acceptable formats include xxx.yy.z in the path of imagePath
func parseTargetVersion(imagePath string) (string, error) {
	u, uErr := url.Parse(imagePath)
	if uErr != nil {
		return "", uErr
	}
	_, version := path.Split(u.Path)
	match := reTargetVersion.FindStringSubmatch(version)
	if match == nil {
		return "", fmt.Errorf("parse target version: no cros version found in %s", imagePath)
	}
	return match[0], nil
}

func (s *server) provision(req *tls.ProvisionRequest, op *longrunning.Operation) {
	log.Printf("Provisioning: Started Operation=%v", op)

	// Set a timeout for provisioning.
	// TODO(kimjae): Tie the context with timeout to op.
	ctx, cancel := context.WithTimeout(context.TODO(), time.Hour)
	defer cancel()

	// Always sets the op to done and update the Operation with lroMgr.
	defer func() {
		op.Done = true
		if err := s.lroMgr.update(op); err != nil {
			log.Printf("Provision goroutine (not fatal): %s", err)
		}
		log.Printf("Provisioning: Finished Operation=%v", op)
	}()

	imagePath, err := parseImagePath(req)
	if err != nil {
		op.Result = newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provision: unsupported ProvisionRequest_ChromeOSImage_PathOneof in request, %s", err),
			tls.ProvisionResponse_REASON_INVALID_REQUEST)
		return
	}

	targetVersion, err := parseTargetVersion(imagePath)
	if err != nil {
		op.Result = newOperationError(
			codes.InvalidArgument,
			fmt.Sprintf("provision: bad ProvisionRequest_ChromeOSImage_GsPathPrefix in request, %s", err),
			tls.ProvisionResponse_REASON_INVALID_REQUEST)
		return
	}

	// Verify that the DUT is reachable.
	addr, err := s.getSSHAddr(ctx, req.GetName())
	if err != nil {
		op.Result = newOperationError(
			codes.FailedPrecondition,
			fmt.Sprintf("provision: DUT SSH address unattainable prior to provisioning, %s", err),
			tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
		return
	}

	// Connect to the DUT.
	c, err := s.clientPool.Get(addr)
	if err != nil {
		op.Result = newOperationError(
			codes.FailedPrecondition,
			fmt.Sprintf("provision: DUT unreachable prior to provisioning (SSH client), %s", err),
			tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
		return
	}
	defer s.clientPool.Put(addr, c)
	session, err := c.NewSession()
	if err != nil {
		op.Result = newOperationError(
			codes.FailedPrecondition,
			fmt.Sprintf("provision: DUT unreachable prior to provisioning (SSH session), %s", err),
			tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
		return
	}
	session.Close()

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
	// Get the current OS version.
	version, err := getOSVersion(c)
	if err != nil {
		op.Result = newOperationError(
			codes.Aborted,
			fmt.Sprintf("provision: failed to get the OS version from DUT, %s", err),
			tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return
	}
	// Only provision the OS if the DUT is not on the requested version.
	if version != targetVersion {
		if err := provisionOS(c, op, imagePath); err != nil {
			return
		}
		// After a reboot, need a new client connection so close the old one.
		c.knownGood = false
		c.Close()
		// Try to reconnect for a least 300 seconds.
		// TODO(kimjae): Make this connection verification into a function.
		for i := 0; i < 300; i++ {
			c, err = s.clientPool.Get(addr)
			if err != nil {
				// Try to reconnect again after a delay.
				time.Sleep(time.Second)
				continue
			}
			break
		}
		session, err := c.NewSession()
		if err != nil {
			op.Result = newOperationError(
				codes.FailedPrecondition,
				fmt.Sprintf("provision: DUT unreachable after provisioning the OS, %s", err),
				tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
			return
		}
		session.Close()
	} else {
		log.Printf("Provision skipped as DUT is already on version %s", version)
	}

	// Provision DLCs.
	if err := provisionDLCs(c, imagePath, req.GetDlcSpecs()); err != nil {
		op.Result = newOperationError(
			codes.Aborted,
			fmt.Sprintf("provision: failed to provision the DLCs, %s", err),
			tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return
	}
}
