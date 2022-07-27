// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const (
	tempDirectoryMask = "/tmp/gmscore_XXXXXX"
)

// copyFileToServer copies a file from local to a remote server under remotePath
// If remotePath is not given, this will create a temp directory to hold the file.
// The function returns the final location of the uploaded file.
func copyFileToServer(ctx context.Context, sshClient *ssh.Client, localPath string, remotePath string) (string, error) {
	// Create new SFTP client
	sc, err := sftp.NewClient(sshClient)

	fileName := filepath.Base(localPath)
	if remotePath == "" {
		// if remotePath is not provided, a temporary directory will be created
		cmdOut, err := runCmdOutput(sshClient, fmt.Sprintf("mktemp -d %s", tempDirectoryMask))
		if err != nil {
			return "", fmt.Errorf("copyFileToServer: cannot create temp directory %v", err)
		}
		parent := strings.Trim(cmdOut, " \n")
		remotePath = path.Join(parent, fileName)
	} else {
		// Ensure that the directories are created. Make remote directories recursion
		parent := filepath.Dir(remotePath)
		_, err := runCmdOutput(sshClient, fmt.Sprintf("mkdir -p %s", parent))
		if err != nil {
			return "", fmt.Errorf("copyFileToServer: cannot create directory %s %v", parent, err)
		}
	}

	srcFile, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to open local file: %v", err)
	}
	defer srcFile.Close()

	dstFile, err := sc.OpenFile(remotePath, (os.O_WRONLY | os.O_CREATE | os.O_TRUNC))
	if err != nil {
		return "", fmt.Errorf("failed to open remote file: %v", err)
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return "", fmt.Errorf("failed to copy to remote file: %v", err)
	}

	return remotePath, nil
}

func removeFileFromServer(ctx context.Context, sshClient *ssh.Client, remotePath string) error {
	return runCmd(sshClient, fmt.Sprintf("rm %s", remotePath))
}
