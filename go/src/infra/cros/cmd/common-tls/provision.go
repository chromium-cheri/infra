// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/golang/protobuf/ptypes"
	"github.com/golang/protobuf/ptypes/any"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
)

// Helper in creating Operation_Error and marshals ErrorInfo.
func createOperationError(c codes.Code, msg string, reason tls.ProvisionResponse_Reason) *longrunning.Operation_Error {
	err_info := &errdetails.ErrorInfo{
		Reason: reason.String(),
	}
	a, err := ptypes.MarshalAny(err_info)
	if err != nil {
		panic(err)
	}
	return &longrunning.Operation_Error{
		Error: &longrunning.Status{
			Code:    int32(c),
			Message: msg,
			Details: []*any.Any{a},
		},
	}
}

// Runs a given command and returns the error in the channel.
func runCmd(c *ssh.Client, cmd string, errCh chan<- error) {
	s, err := c.NewSession()
	if err != nil {
		errCh<-err
		return
	}
	defer s.Close()
	if err := s.Run(cmd); err != nil {
		errCh<-err
	} else {
		errCh<-nil
	}
}

// Returns the next kernel and root partitions to update.
func getPartitionsToUpdate(c *ssh.Client) (string, string, error) {
	// Runs a given command and returns the stdout or error.
	runCmdOutput := func(cmd string) (string, error) {
		s, err := c.NewSession()
		if err != nil {
			return "", err
		}
		defer s.Close()
		if b, err := s.Output(cmd); err != nil {
			return "", err
		} else {
			return string(b), nil
		}
	}

	var err error

	// Example 1: "/dev/nvme0n1p3"
	// Example 2: "/dev/sda3"
	var curRoot string
	curRoot, err = runCmdOutput("rootdev -s")
	if err != nil {
		return "", "", err
	}
	curRoot = strings.TrimSpace(curRoot)
	fmt.Println("curRoot", curRoot)

	// Example 1: "/dev/nvme0n1"
	// Example 2: "/dev/sda"
	var rootDisk string
	rootDisk, err = runCmdOutput("rootdev -s -d")
	if err != nil {
		return "", "", err
	}
	rootDisk = strings.TrimSpace(rootDisk)
	fmt.Println("rootDisk", rootDisk)

	// Handle /dev/mmcblk0pX, /dev/sdaX, etc style partitions.
	// Example 1: "3"
	// Example 2: "3"
	var rootPartNum string
	const (
		commonSh = ". /usr/share/misc/chromeos-common.sh"
	)
	rootPartNum, err = runCmdOutput(fmt.Sprintf("%s && get_partition_number %s", commonSh, curRoot))
	if err != nil {
		return "", "", err
	}
	rootPartNum = strings.TrimSpace(rootPartNum)
	fmt.Println("rootPartNum", rootPartNum)

	// Example 1: "p3"
	// Example 2: "3"
	rootPartNumWithDelim := strings.TrimPrefix(curRoot, rootDisk)
	fmt.Println("Got root part num with delim: ", rootPartNumWithDelim)

	// Example 1: "p"
	// Example 2: ""
	rootPartDelim := strings.TrimSuffix(rootPartNumWithDelim, rootPartNum)
	fmt.Println("Got root part delim: ", rootPartDelim)

	// Read in the PARTITION_NUM_[ROOT|KERN]_[A|B] variables.
	const (
		gptCmd = ". /usr/sbin/write_gpt.sh && load_base_vars"
	)
	var partNumRootA, partNumRootB, partNumKernA, partNumKernB string
	for _, pr := range []struct{
		Env string
		To *string
	}{
		{"PARTITION_NUM_ROOT_A", &partNumRootA},
		{"PARTITION_NUM_ROOT_B", &partNumRootB},
		{"PARTITION_NUM_KERN_A", &partNumKernA},
		{"PARTITION_NUM_KERN_B", &partNumKernB},
	} {
		*pr.To, err = runCmdOutput(fmt.Sprintf("%s && echo -n $%s", gptCmd, pr.Env))
		if err != nil {
			return "", "", err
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
		return "", "", errors.New("Unexpected root partition")
	}
	return nextKern, nextRoot, nil
}
