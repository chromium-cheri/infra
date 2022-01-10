// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package docker

import (
	"bufio"
	"bytes"
	"context"
	base_error "errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"go.chromium.org/luci/common/errors"
)

// https://paste.googleplex.com/4938857876291584
// https://pkg.go.dev/github.com/docker/docker@v20.10.12+incompatible/client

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
	name          string         // empty if servod is not running inside a docker container
	servodPort    int
}

func NewClient(ctx context.Context, containerName string, servodPort int) (dc *dockerClient, retErr error) {
	dc = &dockerClient{
		servodPort: servodPort,
		name:       containerName,
	}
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

		// b/207133139, default HTTPClient inside the Docker Client object fails to
		// connects to docker deamon. Create the transport with DialContext and use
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

// exec executes a command against the running container.
func (dc *dockerClient) exec(ctx context.Context, args ...string) (int, []byte, error) {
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
		return -2, nil, err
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
	return exitCode, out, err
}

type DockerStartArgs struct {
	Detached   bool
	ImageName  string
	Name       string
	Ports      map[string]string
	EnvVar     map[string]string
	Volumes    map[string]string
	Network    string
	Privileged bool
	Exec       []string
}

func (dc *dockerClient) StartContainer(ctx context.Context, a DockerStartArgs) (string, string, error) {
	args := []string{"run"}
	if a.Detached {
		args = append(args, "-d")
	}
	args = append(args, "--name", a.Name)
	for k, v := range a.Ports {
		args = append(args, "-p", fmt.Sprintf("%v:%v", k, v))
	}
	for k, v := range a.Volumes {
		args = append(args, "-v", fmt.Sprintf("%v:%v", k, v))
	}
	for k, v := range a.EnvVar {
		args = append(args, "--env", fmt.Sprintf("%v=%v", k, v))
	}
	if a.Privileged {
		args = append(args, "--privileged")
	}
	// Always set to remove container when stop it.
	args = append(args, "--rm")
	if a.Network != "" {
		args = append(args, "--network", a.Network)
	}
	args = append(args, a.ImageName)
	if a.Exec != nil {
		args = append(args, a.Exec...)
	}
	so, se, err := runWithTimeout(ctx, time.Hour, "docker", args...)
	log.Printf("Run docker image %q: output: %s", a.Name, so)
	if err != nil {
		return so, se, errors.Annotate(err, "run docker image %q: %s", a.Name, se).Err()
	}
	return so, se, nil
}

func (dc *dockerClient) StopContainer(ctx context.Context, name string) error {
	err := dc.RemoveContainer(ctx, name, true)
	return errors.Annotate(err, "docker stop container %s", name).Err()
}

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
	_, o, err := dc.exec(ctx, cmd...)
	if err != nil {
		return "", errors.Annotate(err, "docker run").Err()
	}
	return string(o), nil
}

// Copy copies the file to the container.
func (dc *dockerClient) CopyToContainer(ctx context.Context) error {
	return errors.Reason("Not ready yet!").Err()
}

func (dc *dockerClient) CopyFromContainer(ctx context.Context) error {
	return errors.Reason("Not ready yet!").Err()
}

func (dc *dockerClient) CreateNetwork(ctx context.Context) error {
	return errors.Reason("Not ready yet!").Err()
}

func (dc *dockerClient) RemoveNetwork(ctx context.Context) error {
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

func (dc *dockerClient) ContainerIsUp(ctx context.Context, containerName string) (bool, error) {
	containers, err := dc.client.ContainerList(ctx, types.ContainerListOptions{})
	if err != nil {
		return false, errors.Annotate(err, "container is up: list of containers").Err()
	}
	for _, c := range containers {
		for _, n := range c.Names {
			// Remove first chat as names look like `/some_name` where user mostly use 'some_name'.
			if n[1:] == containerName {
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
	// Any image we use need to be downladed by 2 minutes.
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
