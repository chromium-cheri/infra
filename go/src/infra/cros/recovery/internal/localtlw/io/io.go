// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package io

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
)

// These constants avoid magic numbers in the code. E.g. if we ever
// decide to change the default port etc, this will be the single
// place to change.
const (
	// the command use for creating as well as extracting the data
	// that is being copied
	tarCmd = "tar"

	// the port number to be used for creating SSH connections to
	// the remote device.
	defaultSSHPort = 22

	// permissions for use during potential destination directory
	// creation.
	dirPermission = os.FileMode(0755)
)

// CopyFileFrom copies data from remote device to local machine. req
// contains the complete path of the source on the remote machine, and
// the complete path of the destination directory on the local machine
// where the data will be copied. The destination path is just the
// directory name, and does not include the filename.
func CopyFileFrom(ctx context.Context, pool *sshpool.Pool,
	req *tlw.CopyRequest) error {

	if err := validateParams(ctx, pool, req); err != nil {
		return errors.Annotate(err, "parameter validation failed.").Err()
	}

	if flagPtr, err := ensureDirExists(req.PathDestination); err != nil {
		return errors.Annotate(err, "error while ensuring that destination directory exists.").Err()
	} else if *flagPtr {
		log.Debug(ctx, "Directory :%s already exists.", req.PathDestination)
	} else {
		log.Debug(ctx, "Created the directory :%s.", req.PathDestination)
	}

	addr := net.JoinHostPort(req.Resource, strconv.Itoa(defaultSSHPort))
	client, err := pool.Get(addr)
	if err != nil {
		return errors.Annotate(err, "failed to get client %s from pool.", addr).Err()
	}
	defer pool.Put(addr, client)

	session, err := client.NewSession()
	if err != nil {
		return errors.Annotate(err, "failed to create SSH session.").Err()
	}
	defer session.Close()

	remoteSrc := req.PathSource
	remoteFileName := filepath.Base(remoteSrc)

	rCmd := fmt.Sprintf("%s -c --gzip -C %s %s", tarCmd, filepath.Dir(remoteSrc), remoteFileName)

	p, err := session.StdoutPipe()
	if err != nil {
		return errors.Annotate(err, "CopyFileFrom: error with obtaining the stdout pipe.").Err()
	}
	if err := session.Start(rCmd); err != nil {
		return errors.Annotate(err, "CopyFileFrom: error with starting the remote command %s.", rCmd).Err()
	}
	defer session.Close()

	destFileName := filepath.Join(req.PathDestination, remoteFileName)
	log.Debug(ctx, "Destination :%s.", destFileName)

	tmpDir, err2 := ioutil.TempDir("", remoteFileName+".")

	if err2 != nil {
		return errors.Annotate(err2, "CopyFileFrom: error with creating temporary dir %s.", tmpDir).Err()
	}

	defer os.RemoveAll(tmpDir)

	lCmd := exec.CommandContext(ctx, tarCmd, "-x", "--gzip",
		"-C", tmpDir)
	lCmd.Stdin = p

	if err := lCmd.Run(); err != nil {
		return errors.Annotate(err, "CopyFileFrom: error with running the local command.").Err()
	}

	var tmpLocalFile = filepath.Join(tmpDir, remoteFileName)

	if err := os.Rename(tmpLocalFile, destFileName); err != nil {
		return errors.Annotate(err, "CopyFileFrom: moving local file :%s: to :%s: failed.", tmpLocalFile, destFileName).Err()
	}

	log.Debug(ctx, "Successfully moved :%s: to :%s.", tmpLocalFile, destFileName)
	return nil
}

// CopyFileFrom copies a directory from remote device to local
// machine. req contains the complete path of the source directory on
// the remote machine, and the complete path of the destination
// directory on the local machine where the source directory will be
// copied. The destination path is just the directory name, and does
// not include the filename.
func CopyDirectoryFrom(ctx context.Context, pool *sshpool.Pool, req *tlw.CopyRequest) error {
	return CopyFileFrom(ctx, pool, req)
}

// CopyFileTo copies a single file from local machine to remote
// device. req contains the complete path of the source file on the
// local machine, and the complete path of the destination directory
// on the remote device where the source file will be copied.
func CopyFileTo(ctx context.Context, pool *sshpool.Pool,
	req *tlw.CopyRequest) error {

	if err := validateParams(ctx, pool, req); err != nil {
		return errors.Annotate(err, "parameter validation failed.").Err()
	}

	if flagPtr, err := pathExists(req.PathSource, false); err != nil {
		return errors.Annotate(err, "error while checking whether the source file exists.").Err()
	} else if *flagPtr {
		log.Debug(ctx, "File :%s exists.", req.PathSource)
	} else {
		return errors.Annotate(err, "source file %s does not exist file exist", req.PathSource).Err()
	}

	addr := net.JoinHostPort(req.Resource, strconv.Itoa(defaultSSHPort))
	client, err := pool.Get(addr)
	if err != nil {
		return errors.Annotate(err, "failed to get client %s from pool", addr).Err()
	}
	defer pool.Put(addr, client)

	session, err := client.NewSession()
	if err != nil {
		return errors.Annotate(err, "failed to create SSH session.").Err()
	}
	defer session.Close()

	lCmd := exec.Command(tarCmd, "-c", "--gzip", "-C", filepath.Dir(req.PathSource), filepath.Base(req.PathSource))
	p, err := lCmd.StdoutPipe()
	if err != nil {
		return errors.Annotate(err, "could not obtain the stdout pipe.").Err()
	}

	if err := lCmd.Start(); err != nil {
		return errors.Annotate(err, "could not execute local command %s", lCmd).Err()
	}

	defer lCmd.Wait()
	defer syscall.Kill(lCmd.Process.Pid, syscall.SIGKILL)

	p2, err2 := session.StdinPipe()
	if err2 != nil {
		return errors.Annotate(err, "error with obtaining stdin pipe for the SSH Session.").Err()
	}

	uploadErrors := make(chan error)
	var wg sync.WaitGroup
	wg.Add(1)
	go func(wg1 *sync.WaitGroup) {
		defer wg1.Done()
		if _, err := io.Copy(p2, p); err != nil {
			uploadErrors <- errors.Annotate(err, "error with copying contents from local stdout to remote stdin.").Err()
		}
		defer p2.Close()
	}(&wg)

	rCmd := fmt.Sprintf("%s -x --gzip -C %s", tarCmd, req.PathDestination)
	wg.Add(1)

	go func(wg2 *sync.WaitGroup) {
		defer wg2.Done()
		if err := session.Start(rCmd); err != nil {
			uploadErrors <- errors.Annotate(err, "remote device could not read the uploaded contents.").Err()
		} else if err := session.Wait(); err != nil {
			uploadErrors <- errors.Annotate(err, "remote command did not exit cleanly.").Err()
		}
	}(&wg)
	wg.Wait()

	select {
	case e, ok := <-uploadErrors:
		if ok {
			return e
		} else {
			// No one is closing the channel, but we want
			// to defensively handle this case.
			return nil
		}
	default:
		return nil
	}
}

func validateParams(ctx context.Context, pool *sshpool.Pool,
	req *tlw.CopyRequest) error {
	if pool == nil {
		return errors.New("%s: ssh pool is not initialized")
	} else if req.Resource == "" {
		return errors.New("%s: resource is empty")
	} else if req.PathSource == "" {
		return errors.New("%s: source path is empty")
	} else if req.PathDestination == "" {
		return errors.New("%s: destination path is empty")
	}
	log.Debug(ctx, "Source for transfer: %s.", req.PathSource)
	log.Debug(ctx, "Destination for transfer: %s.", req.PathDestination)
	log.Debug(ctx, "Resource :%s.", req.Resource)
	return nil
}

// ensureDirExists checks whether directory with path 'd' exists or
// not. If it does not exist, the function creates such a
// directory. Dereferencing the first value returned from this
// function will result in true if the directory pre-exists exists,
// and false if it does not pre-exist. If any errors occur, the second
// value returned from the function indicates the error, and the first
// value returned is nil.
func ensureDirExists(d string) (*bool, error) {
	s, err := os.Stat(d)
	if err != nil {
		if os.IsNotExist(err) {
			f := false
			return &f, os.MkdirAll(d, dirPermission)
		}
		// This means that 'err' is not known to report
		// whether or not the file or directory already
		// exists. Hence we cannot proceed with checking
		// whether the directory pre-exists, or creating
		// directory.
		return nil, fmt.Errorf("cannot determine if %s exists", d)
	}
	t := true
	if s.IsDir() {
		return &t, nil
	}
	return &t, fmt.Errorf("cannot create directory %s: it is a pre-existing file", d)
}

// pathExists checks whether the path f exists, and is of the type
// specified by d. A value of true for d connotes a directory, and a
// value of false connotes a file. Dereferencing the first returned
// value results in true if the path exists and if of the expected
// type and false otherwise. The second value returned indicates
// whether any errors occured while checking for existence of the
// path.
func pathExists(f string, d bool) (*bool, error) {
	s, err := os.Stat(f)
	if err != nil {
		if os.IsNotExist(err) {
			b := false
			return &b, nil
		}

		// This will happen when 'err' is not known to report
		// whether or not 'f' already exists.
		return nil, fmt.Errorf("IsExistingDir: Could not determine if %s exists:%v", f, err)
	}
	var b bool
	if (d && s.IsDir()) || (!d && !s.IsDir()) {
		// f is of the type expressed by d
		b = true
		return &b, nil
	} else {
		// f is not of the type expressed by d
		b = false
		if d {
			err = fmt.Errorf("found %s is a file, it was expected to be a directory", f)
		} else {
			err = fmt.Errorf("found %s is a directory, it was expected to be a file", f)
		}
		return &b, err
	}
}
