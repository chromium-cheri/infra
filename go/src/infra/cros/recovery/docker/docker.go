// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package docker

// TODO: Move package to common lib when developing finished.

import (
	"bytes"
	"context"
	base_error "errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"go.chromium.org/luci/common/errors"
)

const (
	startContainer = "docker run -d -v /dev:/dev -v satlab-1234567890-host1-docker_servod_log:/var/log/servod_9999/ --privileged --name satlab-1234567890-host1-docker_servod us-docker.pkg.dev/chromeos-partner-moblab/common-core/servod:release tail -f /dev/null"
	stopContainer  = "docker stop"

	dockerSocketFilePath = "/var/run/docker.sock"
	dockerTcpPath        = "tcp://192.168.231.1:2375"
)

// Proxy wraps a Servo object and forwards connections to the servod instance
// over SSH if needed.
type dockerClient struct {
	servoHostname string
	client        *client.Client // nil if servod is not running inside a docker container
}

// NewClient creates client to work with docker client.
func NewClient(ctx context.Context) (dc *dockerClient, retErr error) {
	dc = &dockerClient{}
	var err error
	dc.client, err = createDockerClient(ctx)
	if err != nil {
		log.Printf("New docker client: failed to create docker client: %s", err)
		if dc.client != nil {
			dc.client.Close()
		}
		return nil, err
	}
	return dc, nil
}

func createDockerClient(ctx context.Context) (*client.Client, error) {
	// Create Docker Client.
	// If the dockerd socket exists, use the default option.
	// Otherwise, try to use the tcp connection local host IP 192.168.231.1:2375
	// for satlab device.
	if _, err := os.Stat(dockerSocketFilePath); err != nil {
		if !base_error.Is(err, os.ErrNotExist) {
			return nil, err
		}
		log.Printf("Docker client connecting over TCP")

		// Default HTTPClient inside the Docker Client object fails to
		// connects to docker daemon. Create the transport with DialContext and use
		// this while initializing new docker client object.
		timeout := time.Duration(1 * time.Second)
		transport := &http.Transport{
			DialContext: (&net.Dialer{
				Timeout: timeout,
			}).DialContext,
		}
		c := http.Client{Transport: transport}

		return client.NewClientWithOpts(client.WithHost(dockerTcpPath), client.WithHTTPClient(&c), client.WithAPIVersionNegotiation())
	}
	log.Printf("Docker client connecting over docker.sock")
	return client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
}

// StartContainerRequest holds info to start container.
type StartContainerRequest struct {
	// Name set for created container.
	Name       string
	Detached   bool
	ImageName  string
	Ports      map[string]string
	EnvVar     map[string]string
	Volumes    map[string]string
	Network    string
	Privileged bool
	Exec       []string
}

// StartContainer pull and start container by request.
func (dc *dockerClient) StartContainer(ctx context.Context, req *StartContainerRequest) (string, string, error) {
	// TODO: migrate to use docker SDK.
	args := []string{"run"}
	if req.Detached {
		args = append(args, "-d")
	}
	args = append(args, "--name", req.Name)
	for k, v := range req.Ports {
		args = append(args, "-p", fmt.Sprintf("%v:%v", k, v))
	}
	for k, v := range req.Volumes {
		args = append(args, "-v", fmt.Sprintf("%v:%v", k, v))
	}
	for k, v := range req.EnvVar {
		args = append(args, "--env", fmt.Sprintf("%v=%v", k, v))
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
	if req.Exec != nil {
		args = append(args, req.Exec...)
	}
	so, se, err := runWithTimeout(ctx, time.Hour, "docker", args...)
	log.Printf("Run docker image %q: output: %s", req.Name, so)
	if err != nil {
		return so, se, errors.Annotate(err, "run docker image %q: %s", req.Name, se).Err()
	}
	return so, se, nil
}

// StopContainer stops running container.
func (dc *dockerClient) StopContainer(ctx context.Context, name string) error {
	err := dc.RemoveContainer(ctx, name, true)
	return errors.Annotate(err, "docker stop container %s", name).Err()
}

// RemoveContainer removes existed container.
func (dc *dockerClient) RemoveContainer(ctx context.Context, name string, force bool) error {
	args := []string{"rm", name}
	if force {
		args = append(args, "--force")
	}
	err := exec.CommandContext(ctx, "docker", args...).Run()
	return errors.Annotate(err, "docker remove container  %s", name).Err()
}

// Run executes command on running container.
func (dc *dockerClient) ExecContainer(ctx context.Context, cmd ...string) (string, error) {
	return "", errors.Reason("Not ready yet!").Err()
}

// Copy copies the file to the container.
func (dc *dockerClient) CopyToContainer(ctx context.Context) error {
	return errors.Reason("Not ready yet!").Err()
}

// Copy copies the file from the container.
func (dc *dockerClient) CopyFromContainer(ctx context.Context) error {
	return errors.Reason("Not ready yet!").Err()
}

// CreateNetwork created docker network.
func (dc *dockerClient) CreateNetwork(ctx context.Context, name string) error {
	return errors.Reason("Not ready yet!").Err()
}

// RemoveNetwork removes docker network.
func (dc *dockerClient) RemoveNetwork(ctx context.Context, name string) error {
	return errors.Reason("Not ready yet!").Err()
}

// PrintAllContainers prints all active containers.
func (dc *dockerClient) PrintAllContainers(ctx context.Context) error {
	containers, err := dc.client.ContainerList(ctx, types.ContainerListOptions{})
	if err != nil {
		return errors.Annotate(err, "docker print all").Err()
	}
	for _, container := range containers {
		log.Printf("docker ps: %s %s\n", container.ID[:10], container.Image)
	}
	return nil
}

// ContainerIsUp checks is container is up.
func (dc *dockerClient) ContainerIsUp(ctx context.Context, name string) (bool, error) {
	containers, err := dc.client.ContainerList(ctx, types.ContainerListOptions{})
	if err != nil {
		return false, errors.Annotate(err, "container is up: fail to get a list of containers").Err()
	}
	for _, c := range containers {
		for _, n := range c.Names {
			// Remove first chat as names look like `/some_name` where user mostly use 'some_name'.
			if n[1:] == name {
				return true, nil
			}
		}
	}
	return false, nil
}

// PullImage checks if image is present locally and if not pull it.
func (dc *dockerClient) PullImage(ctx context.Context, imageName string) error {
	// First check the Verify that image is available local.
	// Pull image if not found in the list.
	images, err := dc.client.ImageList(ctx, types.ImageListOptions{
		All: false,
	})
	if err != nil {
		return errors.Annotate(err, "docker pull image %s", imageName).Err()
	}
	for _, image := range images {
		for _, rt := range image.RepoTags {
			if rt == imageName {
				log.Printf("Image pull: image found in local cache.")
				return nil
			}
		}
	}
	log.Printf("Image pull: image not found in local cache. Proceed with download it.")
	// Any image we use need to be downloaded by 2 minutes.
	timeout := 2 * time.Minute
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cw := make(chan error, 1)
	go func() {
		rc, err := dc.client.ImagePull(ctx, imageName, types.ImagePullOptions{
			All: false,
		})
		defer func() {
			if rc != nil {
				if err := rc.Close(); err != nil {
					log.Printf("docker pull image: fail close the pull request: %s", err)
				}
			}
		}()
		cw <- errors.Annotate(err, "docker pull image %s", imageName).Err()
	}()
	select {
	case e := <-cw:
		return errors.Annotate(e, "run with timeout %s", timeout).Err()
	case <-ctx.Done():
		return errors.Reason("run with timeout %s: excited timeout", timeout).Err()
	}
}

// runWithTimeout runs command with timeout limit.
func runWithTimeout(ctx context.Context, timeout time.Duration, command string, args ...string) (stdout string, stderr string, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cw := make(chan error, 1)
	var se, so bytes.Buffer
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stderr = &se
	cmd.Stdout = &so
	defer func() {
		stdout = so.String()
		stderr = se.String()
	}()
	go func() {
		log.Printf("Run cmd: %s", cmd)
		cw <- cmd.Run()
	}()
	select {
	case e := <-cw:
		err = errors.Annotate(e, "run with timeout %s", timeout).Err()
		return
	case <-ctx.Done():
		err = errors.Reason("run with timeout %s: excited timeout", timeout).Err()
		return
	}
}
