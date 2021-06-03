// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package localtlw

import (
	"bytes"
	"io"
	"log"
	"net"
	"strconv"
	"time"

	"go.chromium.org/luci/common/errors"
	"golang.org/x/crypto/ssh"

	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
)

const defaultSSHUser = "root"

type sshClient struct {
	pool *sshpool.Pool
}

// NewSHHClient creates sshClient to perform task by ssh access on hosts.
func NewSHHClient() (*sshClient, error) {
	config := &ssh.ClientConfig{
		User:            defaultSSHUser,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         time.Duration(60) * time.Second,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(SSHSigner)},
	}
	c := &sshClient{
		pool: sshpool.New(config),
	}
	return c, nil
}

// Close closes all SSH Pool.
func (c *sshClient) Close() error {
	if c == nil {
		return nil
	}
	return c.pool.Close()
}

// Run executes command on the target address.
func (c *sshClient) Run(addr string, cmd string) *tlw.RunResult {
	result := &tlw.RunResult{
		Command:  cmd,
		ExitCode: -1,
	}
	if addr == "" {
		result.Stderr = errors.Reason("run SSH: addr is empty").Err().Error()
		return result
	} else if cmd == "" {
		result.Stderr = errors.Reason("run SSH %q: cmd is empty", addr).Err().Error()
		return result
	}
	host := net.JoinHostPort(addr, strconv.Itoa(22))
	sc, err := c.pool.Get(host)
	if err != nil {
		result.Stderr = errors.Annotate(err, "run SSH %q", host).Err().Error()
		return result
	}
	defer c.pool.Put(host, sc)
	err = internalSSHRun(cmd, sc, result)
	if err != nil {
		result.Stderr = errors.Annotate(err, "run SSH %q", host).Err().Error()
	}
	log.Printf("Run SSH %q: Cmd: %q; ExitCode: %d; Stdout: %q;  Stderr: %q\n", addr, result.Command, result.ExitCode, result.Stdout, result.Stderr)
	return result
}

func internalSSHRun(cmd string, client *ssh.Client, result *tlw.RunResult) (err error) {
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()
	stdOut := bytes.Buffer{}
	stdErr := bytes.Buffer{}
	session.Stdout = &stdOut
	session.Stderr = &stdErr

	err = session.Run(cmd)

	result.Stdout = readBuffer(stdOut)
	result.Stderr = readBuffer(stdErr)
	if err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok {
			result.ExitCode = exitErr.ExitStatus()
		}
	} else {
		result.ExitCode = 0
	}
	return err
}

func readBuffer(b bytes.Buffer) string {
	var result string
	if b.Len() > 0 {
		for {
			line, err := b.ReadString('\n')
			result += line
			if err != nil {
				if err == io.EOF {
					break
				}
				log.Printf("Error while reading the buffer: %s\n", err)
			}
			// if reading finished then stop reading buffer
			if b.Len() == 0 {
				break
			}
		}
	}
	return result
}
