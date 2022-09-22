// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package docker

// TODO: Move package to common lib when developing finished.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"github.com/containers/podman/v4/pkg/api/handlers"
	"github.com/containers/podman/v4/pkg/bindings"
	"github.com/containers/podman/v4/pkg/bindings/containers"
	"github.com/containers/podman/v4/pkg/bindings/images"
	"github.com/containers/podman/v4/pkg/specgen"
	"github.com/docker/docker/api/types"

	"infra/cros/recovery/internal/log"
)

const (
	podmanSocket = "unix:/run/podman/podman.sock"
)

type podmanConn struct {
	conn context.Context
}

// GetPodmanConn creates podman binding context, if does not exist yet.
// If it already exists, it returns existsing context.
func NewPodmanConn(ctx context.Context) (*podmanConn, error) {
	client, _ := bindings.GetClient(ctx)
	var conn context.Context
	if client != nil {
		log.Debugf(ctx, "NewConn GetClient already exists client connection context.")
		conn = ctx
	} else {
		var err error
		conn, err = bindings.NewConnection(ctx, podmanSocket)
		if err != nil {
			return nil, errors.Annotate(err, "NewPodmanConn error:").Err()
		}
	}
	return &podmanConn{conn}, nil
}

// Pull is pulling docker image.
//
// The pull that it will verify is image is latest version with required tag.
// If image is already latest the process will finished without any errors.
func (d *podmanConn) Pull(ctx context.Context, imageName string, timeout time.Duration) error {
	if imageName == "" {
		return errors.Reason("pull: name is not provided").Err()
	}
	// Timeouts less than 1 second are too short for docker pull to realistically finish.
	if timeout < time.Second {
		return errors.Reason("pull: timeout %v is less than 1 second", timeout).Err()
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Only able to pull image from public registry.
	resStr, err := images.Pull(ctx, imageName, &images.PullOptions{})
	if err != nil {
		log.Debugf(ctx, "Run image pull %q: err: %v", imageName, err)
		return errors.Annotate(err, "pull image").Err()
	}

	log.Debugf(ctx, "Run image pull %q: stdout: %v", imageName, resStr)
	return nil
}

// Start pull and start container by request.
// More details https://github.com/containers/podman/blob/main/pkg/bindings/README.md
func (d *podmanConn) Start(ctx context.Context, containerName string, req *ContainerArgs, timeout time.Duration) (*StartResponse, error) {
	if containerName == "" {
		return nil, errors.Reason("start: containerName is not provided").Err()
	}
	// Timeouts less than 1 second are too short for docker run to realistically finish.
	if timeout < time.Second {
		return nil, errors.Reason("start: timeout %v is less than 1 second", timeout).Err()
	}
	err := d.Pull(ctx, req.ImageName, timeout)
	if err != nil {
		return nil, errors.Reason("Fail to pull image: %q", req.ImageName).Err()
	}

	s := specgen.NewSpecGenerator(req.ImageName, false)
	s.Name = containerName
	createResponse, err := containers.CreateWithSpec(d.conn, s, nil)
	if err != nil {
		return nil, errors.Reason("Fail to create start spec for %s: %q", req.ImageName, err).Err()
	}

	if err != nil {
		return nil, errors.Annotate(err, "Fail to start container: %q", req.ImageName).Err()
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	outputDone := make(chan error, 1)

	go func() {
		// Demultiplexing the exec stdout into two buffers
		err := containers.Start(ctx, createResponse.ID, &containers.StartOptions{})
		outputDone <- err
	}()
	select {
	case err := <-outputDone:
		if err != nil {
			log.Debugf(ctx, "Fail to start container %q with cmd %+v using image %q\n", containerName, req.Exec, req.ImageName)
			return &StartResponse{ExitCode: 1}, err
		}
		break

	case <-ctx.Done():
		return &StartResponse{ExitCode: 124}, errors.Reason("Start container with timeout %s: exceeded timeout", timeout).Err()
	}
	return &StartResponse{}, err
}

// generateCommandArray takes the raw ContainerArgs we get and convert to an array of strings used to form the docker run command in Start
func generateCommandArray(containerName string, req *ContainerArgs) []string {
	args := []string{"run"}
	if req.Detached {
		args = append(args, "-d")
	}
	args = append(args, "--name", containerName)
	for _, v := range req.PublishPorts {
		args = append(args, "-p", v)
	}
	if len(req.ExposePorts) > 0 {
		for _, v := range req.ExposePorts {
			args = append(args, "--expose", v)
		}
		args = append(args, "-P")
	}
	for _, v := range req.Volumes {
		args = append(args, "-v", v)
	}
	for _, v := range req.EnvVar {
		args = append(args, "--env", v)
	}
	if req.Privileged {
		args = append(args, "--privileged")
	}
	// Always set to remove container when stop it.
	args = append(args, "--rm")
	if req.Network != "" {
		args = append(args, "--network", req.Network)
	}
	args = append(args, req.ImageName)
	if len(req.Exec) > 0 {
		args = append(args, req.Exec...)
	}

	return args
}

// Remove removes existed container.
func (d *podmanConn) Remove(ctx context.Context, containerName string, force bool) error {
	log.Debugf(ctx, "Removing container %q, using force:%v", containerName, force)
	o := &containers.RemoveOptions{Force: &force}
	_, err := containers.Remove(ctx, containerName, o)
	return errors.Annotate(err, "docker remove container  %s", containerName).Err()
}

// Run executes command on running container.
func (d *podmanConn) Exec(ctx context.Context, containerName string, req *ExecRequest) (*ExecResponse, error) {
	if len(req.Cmd) == 0 {
		return &ExecResponse{
			ExitCode: -1,
		}, errors.Reason("exec container: command is not provided").Err()
	}
	if up, err := d.IsUp(ctx, containerName); err != nil {
		return &ExecResponse{
			ExitCode: -1,
		}, errors.Annotate(err, "exec container").Err()
	} else if !up {
		return &ExecResponse{
			ExitCode: -1,
		}, errors.Reason("exec container: container is down").Err()
	}
	return d.execSDK(ctx, containerName, req)
}

// Run executes command on running container using docker SDK.
func (d *podmanConn) execSDK(ctx context.Context, containerName string, req *ExecRequest) (*ExecResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, req.Timeout)
	defer cancel()
	c, err := json.Marshal(req.Cmd)
	if err != nil {
		log.Debugf(ctx, "Run docker exec using sdk %q: err: %v", containerName, err)
		return nil, err
	}
	log.Debugf(ctx, "Docker exec using sdk cmd %s on container %q\n", c, containerName)
	execConfig := &handlers.ExecCreateConfig{
		ExecConfig: types.ExecConfig{
			AttachStdin:  true,
			AttachStdout: true,
			AttachStderr: true,
			Privileged:   true,
			Cmd:          req.Cmd,
		},
	}
	execID, err := containers.ExecCreate(ctx, containerName, execConfig)
	if err != nil {
		return nil, errors.Annotate(err, "exec container: Fail to create exec command.").Err()
	}

	var outBuf, errBuf bytes.Buffer
	attachErr := make(chan error, 1)
	execErr := make(chan error, 1)
	attachReady := make(chan bool, 1)

	go func() {
		err = containers.Attach(ctx, execID, nil, &outBuf, &errBuf, attachReady, &containers.AttachOptions{})
		attachErr <- err
	}()

	select {
	case err := <-attachErr:
		log.Debugf(ctx, "Fail to attach to PID %q, %s", execID, err)
		return &ExecResponse{ExitCode: -1}, errors.Annotate(err, "exec container: Fail to attach to exec process").Err()

	case <-attachReady:
		err = containers.ExecStart(ctx, execID, &containers.ExecStartOptions{})
		if err != nil {
			log.Debugf(ctx, "Fail to exec start PID %q, %s", execID, err)
			return &ExecResponse{ExitCode: -1}, errors.Annotate(err, "exec : Fail to exec start ").Err()
		}
	case err := <-execErr:
		if err != nil {
			log.Debugf(ctx, "Fail to exec cmd %+v on container %q: %s\n", req.Cmd, containerName, err)
			return &ExecResponse{ExitCode: 1}, errors.Annotate(err, "exec error:").Err()
		}
		break

	case <-ctx.Done():
		// TODO check if that is the case for podman when container exec command failed due to timeout
		return &ExecResponse{ExitCode: 124}, errors.Reason("run with timeout %s: exceeded timeout", req.Timeout).Err()
	}

	// get the exit code
	iresp, err := containers.ExecInspect(ctx, execID, nil)
	if err != nil {
		return &ExecResponse{ExitCode: 1}, errors.Annotate(err, "docker exec: fail to get exit code").Err()
	}
	res := &ExecResponse{ExitCode: iresp.ExitCode, Stdout: outBuf.String(), Stderr: errBuf.String()}
	log.Debugf(ctx, "Run docker exec using sdk %q: exitcode: %v", containerName, res.ExitCode)
	log.Debugf(ctx, "Run docker exec using sdk %q: stdout: %v", containerName, res.Stdout)
	log.Debugf(ctx, "Run docker exec using sdk %q: stderr: %v", containerName, res.Stderr)
	log.Debugf(ctx, "Run docker exec using sdk %q: err: %v", containerName, err)
	return res, nil
}

// PrintAllContainers prints all active containers.
func (d *podmanConn) PrintAll(ctx context.Context) error {
	containers, err := containers.List(ctx, &containers.ListOptions{})
	if err != nil {
		return errors.Annotate(err, "PrintAll").Err()
	}
	for _, container := range containers {
		log.Debugf(ctx, "print container: %s %s\n", container.ID[:10], container.Image)
	}
	return nil
}

// ContainerIsUp checks is container is up.
func (d *podmanConn) IsUp(ctx context.Context, containerName string) (bool, error) {
	containers, err := containers.List(ctx, &containers.ListOptions{})
	if err != nil {
		return false, errors.Annotate(err, "container is up: fail to get a list of containers").Err()
	}
	for _, c := range containers {
		for _, n := range c.Names {
			// Remove first chat as names look like `/some_name` where user mostly use 'some_name'.
			if strings.TrimPrefix(n, "/") == containerName {
				return true, nil
			}
		}
	}
	return false, nil
}

// IPAddress reads assigned Ip address for container.
//
// Execution will use docker CLI:
// $ docker inspect '--format={{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' some_container
// 192.168.27.4
func (d *podmanConn) IPAddress(ctx context.Context, containerName string) (string, error) {
	inspectData, err := containers.Inspect(ctx, containerName, &containers.InspectOptions{})
	if err != nil {
		return "", errors.Annotate(err, "container fail to inspect").Err()
	}
	// Get the Docker network set to the container, this is set in the drone env variables.
	// If not found then fall back to default network name.
	cnet := os.Getenv("DOCKER_DEFAULT_NETWORK")
	if cnet == "" {
		cnet = "default_satlab"
	}
	if inspectData.NetworkSettings != nil {
		//TODO find out what a IP is it refering to and if it has IPAddress
		//https://github.com/containers/podman/blob/30231d0da7e6dcf3d6d1f45b10150baae35aaf28/libpod/define/container_inspect.go#L634
		ip := inspectData.NetworkSettings.InspectBasicNetworkConfig.IPAddress
		if ip != "" {
			return ip, nil
		}
		return "", errors.Reason("Could not find the ip for the container %s", containerName).Err()
	}
	return "", errors.Reason("Could not find network settting for the container '%s'.", containerName).Err()
}

// CopyTo copies a file from the host to the container.
func (d *podmanConn) CopyTo(ctx context.Context, containerName string, sourcePath, destinationPath string) error {
	f, err := os.Open(sourcePath)
	if err != nil {
		return errors.Annotate(err, "copy to %q: could not open local file", containerName).Err()
	}
	defer f.Close()
	_, err = containers.CopyFromArchive(ctx, containerName, destinationPath, f)
	return err
}

// CopyFrom copies a file from container to the host.
func (d *podmanConn) CopyFrom(ctx context.Context, containerName string, sourcePath string, destinationPath string) error {
	outFile, err := os.OpenFile(destinationPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		return errors.Annotate(err, "copy from %q: could not create local file", containerName).Err()
	}
	copyErr, err := containers.CopyToArchive(ctx, containerName, sourcePath, outFile)
	if err != nil {
		return errors.Annotate(err, "copy from %q: could not copy remote file", containerName).Err()
	}
	if copyErr != nil {
		return errors.Annotate(err, "copy from %q: could not write to local file", containerName).Err()
	}
	return outFile.Close()
}

// StartCommandString prints the command used in Start to spin up a container
// Uses the same underlying logic as Start to ensure we always print an accurate string
func StartCommandString(containerName string, req *ContainerArgs) string {
	return fmt.Sprintf("docker %v", strings.Trim(fmt.Sprint(generateCommandArray(containerName, req)), "[]"))
}
