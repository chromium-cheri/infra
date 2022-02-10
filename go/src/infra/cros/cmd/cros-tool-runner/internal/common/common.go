// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"bufio"
	"bytes"
	"context"
	"log"
	"os/exec"
	"time"
)

// RunWithTimeout runs command with timeout limit.
func RunWithTimeout(ctx context.Context, cmd *exec.Cmd, timeout time.Duration, block bool) (stdout string, stderr string, err error) {
	// TODO: Implement timeout usage.
	var stdoutReader *bufio.Reader
	var stderrReader *bufio.Reader
	if block {
		var se, so bytes.Buffer
		cmd.Stderr = &se
		cmd.Stdout = &so
		defer func() {
			stdout = so.String()
			stderr = se.String()
		}()
	} else {
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			log.Printf("Failed creating command stdoutpipe: %s", err)
		}
		defer stdout.Close()
		stdoutReader = bufio.NewReader(stdout)

		stderr, err := cmd.StderrPipe()
		if err != nil {
			log.Printf("Failed creating command stderrpipe: %s", err)
		}
		defer stderr.Close()
		stderrReader = bufio.NewReader(stderr)
	}

	log.Printf("Run cmd: %s", cmd)
	if block {
		err = cmd.Run()
	} else {
		err = cmd.Start()
	}

	if err != nil {
		log.Printf("Error found with cmd: %s :: %s", cmd, err)
	}

	if !block {
		// read command's stdout line by line
		go handleReader(stdoutReader, cmd, "log")
		go handleReader(stderrReader, cmd, "err")

		/* // Does not really work as main process do not wait for this process anyway.
		go func() {
			if err := cmd.Wait(); err != nil {
				log.Printf("Error at wait for cmd %s:: %s", cmd, err)
			}
		}()
		*/
	}

	return
}

// handle the stdout and stderr readers
func handleReader(reader *bufio.Reader, cmd *exec.Cmd, iotype string) {
	for {
		str, err := reader.ReadString('\n')
		if err != nil {
			break
		} else {
			log.Printf("%s for cmd %s: %s", iotype, cmd, str)
		}
	}
}
