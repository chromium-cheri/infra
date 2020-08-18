// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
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
	versionRegex   = "[0-9]+\\.[0-9]+\\.[0-9]+"
	releaseVersion = "CHROMEOS_RELEASE_VERSION"
)

// Runs a given command and returns the error in the channel.
func runCmd(c *ssh.Client, cmd string) error {
	s, err := c.NewSession()
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.Run(cmd); err != nil {
		return err
	}
	return nil
}

// Runs a given command and returns the stdout.
func runCmdOutput(c *ssh.Client, cmd string) (string, error) {
	s, err := c.NewSession()
	if err != nil {
		return "", err
	}
	defer s.Close()
	b, err := s.Output(cmd)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Helper in creating Operation_Response and marshals ProvisionResponse.
func createOperationResponse() *longrunning.Operation_Response {
	a, _ := ptypes.MarshalAny(&tls.ProvisionResponse{})
	return &longrunning.Operation_Response{
		Response: a,
	}
}

// Helper in creating Operation_Error and marshals ErrorInfo.
func createOperationError(c codes.Code, msg string, reason tls.ProvisionResponse_Reason) *longrunning.Operation_Error {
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

// Stop system daemons than can interfere with provisioning.
func stopSystemDaemons(c *ssh.Client) error {
	return runCmd(c, "stop ui || true; stop update-engine || true")
}

// Returns the Chrome OS version in the format xxx.yy.z
func gsPathPrefixToCrOSVersion(prefix string) (string, error) {
	u, uErr := url.Parse(prefix)
	if uErr != nil {
		return "", uErr
	}
	_, version := path.Split(u.Path)
	re := regexp.MustCompile(versionRegex)
	match := re.FindStringSubmatch(version)
	if match == nil {
		return "", errors.New("Bad version")
	}
	return match[0], nil
}

func getOSVersion(c *ssh.Client) (string, error) {
	lsbRelease, err := runCmdOutput(c, "cat /etc/lsb-release")
	if err != nil {
		return "", err
	}
	re := regexp.MustCompile(fmt.Sprintf("%s=%s?\n", releaseVersion, versionRegex))
	match := re.FindStringSubmatch(lsbRelease)
	if match == nil {
		return "", fmt.Errorf("Missing %s in lsb-release", releaseVersion)
	}
	return strings.TrimPrefix(strings.TrimSpace(match[0]), fmt.Sprintf("%s=", releaseVersion)), nil
}

type partitionsToUpdate struct {
	Kern string
	Root string
}

// Returns the next kernel and root partitions to update.
func getPartitionsToUpdate(c *ssh.Client) (*partitionsToUpdate, error) {
	// Example 1: "/dev/nvme0n1p3"
	// Example 2: "/dev/sda3"
	curRoot, err := runCmdOutput(c, "rootdev -s")
	if err != nil {
		return nil, err
	}
	curRoot = strings.TrimSpace(curRoot)

	// Example 1: "/dev/nvme0n1"
	// Example 2: "/dev/sda"
	rootDisk, err := runCmdOutput(c, "rootdev -s -d")
	if err != nil {
		return nil, err
	}
	rootDisk = strings.TrimSpace(rootDisk)

	// Handle /dev/mmcblk0pX, /dev/sdaX, etc style partitions.
	// Example 1: "3"
	// Example 2: "3"
	const commonSh = ". /usr/share/misc/chromeos-common.sh"
	rootPartNum, err := runCmdOutput(c, fmt.Sprintf("%s && get_partition_number %s", commonSh, curRoot))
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
	const (
		gptCmd = ". /usr/sbin/write_gpt.sh && load_base_vars"
	)
	var partNumRootA, partNumRootB, partNumKernA, partNumKernB string
	for _, pr := range []struct {
		Env string
		To  *string
	}{
		{"PARTITION_NUM_ROOT_A", &partNumRootA},
		{"PARTITION_NUM_ROOT_B", &partNumRootB},
		{"PARTITION_NUM_KERN_A", &partNumKernA},
		{"PARTITION_NUM_KERN_B", &partNumKernB},
	} {
		*pr.To, err = runCmdOutput(c, fmt.Sprintf("%s && echo -n $%s", gptCmd, pr.Env))
		if err != nil {
			return nil, err
		}
	}

	// Determine the next kernel and root.
	var nextRoot, nextKern string
	switch rootPartNum {
	case partNumRootA:
		nextRoot = rootDisk + rootPartDelim + partNumRootB
		nextKern = rootDisk + rootPartDelim + partNumKernB
	case partNumRootB:
		nextRoot = rootDisk + rootPartDelim + partNumRootA
		nextKern = rootDisk + rootPartDelim + partNumKernA
	default:
		return nil, errors.New("Unexpected root partition")
	}
	return &partitionsToUpdate{
		Kern: nextKern,
		Root: nextRoot,
	}, nil
}

func provisionKern(c *ssh.Client, pathPrefix, kernPartition string) error {
	return runCmd(c, fmt.Sprintf("curl %s/full_dev_part_KERN.bin.gz | gzip -d | dd of=%s obs=2M", pathPrefix, kernPartition))
}

func provisionRoot(c *ssh.Client, pathPrefix, rootPartition string) error {
	return runCmd(c, fmt.Sprintf("curl %s/full_dev_part_ROOT.bin.gz | gzip -d | dd of=%s obs=2M", pathPrefix, rootPartition))
}

func provisionStateful(c *ssh.Client, pathPrefix string) error {
	const (
		statefulPath       = "/mnt/stateful_partition"
		updateStatefulFile = ".update_available"
	)
	return runCmd(c,
		strings.Join(
			[]string{
				// Reset stateful
				fmt.Sprintf("rm -rf %[1]s/%[2]s %[1]s/var_new %[1]s/dev_image_new", statefulPath, updateStatefulFile),
				// Fetch and uncompress stateful
				fmt.Sprintf("curl %s/stateful.tgz | tar --ignore-command-error --overwrite --directory=%s -xzf -", pathPrefix, statefulPath),
				// Set update stateful file to be used after reboot
				fmt.Sprintf("echo -n \"clobber\" > %s/%s", statefulPath, updateStatefulFile),
			},
			" && "))
}

func provisionOS(c *ssh.Client, pathPrefix string, partitions *partitionsToUpdate) []error {
	provisions := []func() error{
		func() error {
			return provisionKern(c, pathPrefix, partitions.Kern)
		},
		func() error {
			return provisionRoot(c, pathPrefix, partitions.Root)
		},
		func() error {
			return provisionStateful(c, pathPrefix)
		},
	}
	// Update kernel, root, and stateful partitions concurrently.
	errCh := make(chan error)
	for _, provision := range provisions {
		go func(f func() error) {
			errCh <- f()
		}(provision)
	}
	var provisionErrs []error
	for range provisions {
		if err := <-errCh; err != nil {
			provisionErrs = append(provisionErrs, err)
		}
	}
	return provisionErrs
}

func setNextKernel(c *ssh.Client, partitions *partitionsToUpdate) error {
	setNextKernelCmds := []string{
		"tmpmnt=$(mktemp -d)",
		fmt.Sprintf("mount -o ro %s ${tmpmnt}", partitions.Root),
		fmt.Sprintf("${tmpmnt}/postinst %s", partitions.Root),
		"umount ${tmpmnt} || true",
		"rmdir ${tmpmnt} || true",
	}
	return runCmd(c, strings.Join(setNextKernelCmds, " && "))
}

func rebootDUT(c *ssh.Client) error {
	return runCmd(c, "(sleep 2 && reboot) &")
}

func verifyDUT(c *ssh.Client) error {
	// Verify that the DUT is reachable after provisioning.
	for i := 0; ; i++ {
		session, err := c.NewSession()
		if err != nil {
			if i < 20 {
				// Try to reconnect again after a delay.
				<-time.After(1 * time.Second)
				continue
			}
			return errors.New("DUT unreachable")
		}
		session.Close()
		return nil
	}
}
