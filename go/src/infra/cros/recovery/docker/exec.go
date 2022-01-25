// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package docker

// TODO: Move package to common lib when developing finished.

import (
	"bufio"
	"context"
	"log"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

// exec executes a command against the running container.
func (dc *DockerClient) exec(ctx context.Context, args ...string) (*ExecContainerResponse, error) {
	// The only user within servod container is root, no sudo needed.
	execConfig := types.ExecConfig{
		AttachStdout: true,
		AttachStderr: true,
		Privileged:   true,
		Cmd:          args,
	}
	log.Printf("Docker Exec: %s", execConfig.Cmd)
	r, err := dc.client.ContainerExecCreate(ctx, dc.name, execConfig)
	if err != nil {
		log.Printf("docker exec: could not create exec configuration to run an exec process. %s", err)
		return &ExecContainerResponse{
			ExitCode: -2,
		}, err
	}
	var wg sync.WaitGroup
	wg.Add(1)
	// Wait for cmd to finish within the Docker container.
	go func(dcl *client.Client) {
		defer wg.Done()
		for {
			iRes, err := dcl.ContainerExecInspect(ctx, r.ID)
			if err != nil || !iRes.Running {
				log.Printf("docker exec: completed exec process.")
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
	}(dc.client)
	var out []byte
	var exitCode int
	wg.Add(1)
	// Get the stdout of the cmd.
	go func(dcl *client.Client) {
		defer wg.Done()
		hRes, err := dcl.ContainerExecAttach(ctx, r.ID, types.ExecStartCheck{})
		if err != nil {
			log.Printf("docker exec: failed to attache a connection to an exec process in the server.")
			return
		}
		defer hRes.Close()
		scanner := bufio.NewScanner(hRes.Reader)

		for scanner.Scan() {
			// First output contains exit code as first byte.
			if len(out) == 0 {
				// log.Printf("docker exec: exit code: %v", scanner.Bytes()[0])
				exitCode = int(scanner.Bytes()[0])
				if len(scanner.Bytes()) > 1 {
					out = append(out, scanner.Bytes()[1:]...)
				}
			} else {
				out = append(out, scanner.Bytes()...)
			}
			out = append(out, '\n')
		}
		if scanErr := scanner.Err(); scanErr != nil {
			log.Printf("docker exec: failed to scan command output.")
			err = scanErr
		}
	}(dc.client)
	wg.Wait()
	return &ExecContainerResponse{
		ExitCode: exitCode,
		Stdout:   string(out),
	}, err
}
