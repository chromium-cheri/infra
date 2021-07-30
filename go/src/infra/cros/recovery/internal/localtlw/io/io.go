// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package io

import (
	"context"
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	lucierrors "go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
)

const (
	tarCmd         = "tar"
	defaultSSHPort = 22
)

// CopyFileFrom copies a single file from remote device to local
// machine. req contains the complete path of the source file on the
// remote machine, and the complete path of the destination directory
// on the local machine where the source file will be copied. The
// destination path is just the directory name, and does not include
// the filename.
func CopyFileFrom(ctx context.Context, pool *sshpool.Pool,
	req *tlw.CopyRequest) error {

	if err := validateParams("CopyFileFrom", ctx, pool, req); err != nil {
		return lucierrors.Annotate(err, "Parameter validation failed.").Err()
	}

	if dirFlag, err := isExistingDir(req.PathDestination); err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("Could not"+
			" determine whether %s is a valid destination",
			req.PathDestination)).Err()
	} else if !dirFlag {
		return lucierrors.Annotate(err, fmt.Sprintf("destination %s"+
			" either does not exist, or is not a directory",
			req.PathDestination)).Err()
	}

	addr := net.JoinHostPort(req.Resource, strconv.Itoa(defaultSSHPort))
	client, err := pool.Get(addr)
	if err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: "+
			"%q: failed to get client from pool:%s", addr, err)).Err()
	}
	defer pool.Put(addr, client)

	session, err := client.NewSession()
	if err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: "+
			"failed to create SSH session")).Err()
	}
	defer session.Close()

	remoteSrc := req.PathSource
	remoteFileName := filepath.Base(remoteSrc)

	rCmd := fmt.Sprintf("%s -c --gzip -C %s %s", tarCmd,
		filepath.Dir(remoteSrc), remoteFileName)

	p, err := session.StdoutPipe()
	if err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: "+
			"error with obtaining the stdout pipe :%v", err)).Err()
	}
	if err := session.Start(rCmd); err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: "+
			"error with starting the remote command %s: %v", rCmd, err)).Err()
	}
	if err := session.Wait(); err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: "+
			"remote command did not cleanly complete: %v", err)).Err()
	}

	destFileName := filepath.Join(req.PathDestination, remoteFileName)
	log.Debug(ctx, "Destination file name :%s.", destFileName)

	tmpDir, err2 := ioutil.TempDir(filepath.Dir(destFileName),
		filepath.Base(destFileName)+".")
	if err2 != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: "+
			"error with creating temporary dir %s :%v", tmpDir, err2)).Err()
	}

	defer os.RemoveAll(tmpDir)

	lCmd := exec.CommandContext(ctx, tarCmd, "-x", "--gzip",
		"-C", tmpDir)
	lCmd.Stdin = p

	if err := lCmd.Run(); err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: error"+
			" with running the local command: %v", err)).Err()
	}

	var tmpLocalFile = filepath.Join(tmpDir, remoteFileName)

	if err := os.Rename(tmpLocalFile, destFileName); err != nil {
		return lucierrors.Annotate(err, fmt.Sprintf("CopyFileFrom: moving "+
			"local file :%s: to :%s: failed %v", tmpLocalFile, destFileName, err)).Err()
	}

	log.Debug(ctx, "Moved :%s: to :%s.", tmpLocalFile, destFileName)
	return nil
}

func validateParams(prefix string, ctx context.Context, pool *sshpool.Pool,
	req *tlw.CopyRequest) error {
	if pool == nil {
		return fmt.Errorf("%s: ssh pool is not initialized", prefix)
	} else if req.Resource == "" {
		return fmt.Errorf("%s: resource is empty", prefix)
	} else if req.PathSource == "" {
		return fmt.Errorf("%s: source path is empty", prefix)
	} else if req.PathDestination == "" {
		return fmt.Errorf("%s: destination path is empty", prefix)
	}
	log.Debug(ctx, "Source for transfer: %s.", req.PathSource)
	log.Debug(ctx, "Destination for transfer: %s.", req.PathDestination)
	log.Debug(ctx, "Resource :%s.", req.Resource)
	return nil
}

func isExistingDir(d string) (bool, error) {
	if s, err := os.Stat(d); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		} else {
			return false, err
		}
	} else {
		return s.IsDir(), nil
	}
}
