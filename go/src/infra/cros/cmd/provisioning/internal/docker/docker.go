// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package docker provide abstaraction to pull/start/stop/remove docker image.
// Package uses docker-cli from running host.
package docker

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
)

const (
	// Deafult docket image tag.
	DefaultImageTag = "stable"
)

// docker holds data to perform docker manipulations.
type Docker struct {
	// Requested docker image, if not exist then use FallbackImageName.
	RequestedImageName string
	// Fall back docker image name. Used if RequestedImageName is empty or image not found.
	FallbackImageName string
	// ServicePort tells which port need to bing bind from docker to the host.
	// Bind is always to the first free port.
	ServicePort int
	// Run container in detach mode.
	Detach bool
	// ContainerName provides name need to be assigned to the container.
	ContainerName string
	// ExecCommand tells if we need run special command when we start container.
	ExecCommand []string
	// Attach volumes to the docker image.
	Volumes []string

	// Successful pulled docker image.
	pulledImage string
	// Started container ID.
	containerID string
	// Running docker port. Expoused for local.
	RunningPort string
}

// PullImage pulls docker image.
// The first we try to pull with required tag and if fail then use default tag. Image with default tag always present in repo.
func (d *Docker) PullImage(ctx context.Context) (err error) {
	if d.RequestedImageName != "" {
		d.pulledImage = d.RequestedImageName
		if err = pullImage(ctx, d.pulledImage); err == nil {
			return nil
		}
	}
	if d.FallbackImageName != "" {
		d.pulledImage = d.FallbackImageName
		if err = pullImage(ctx, d.pulledImage); err == nil {
			return nil
		}
	}
	if err != nil {
		return errors.Annotate(err, "pull image").Err()
	}
	return errors.Reason("pull image: failed").Err()
}

// pullImage pulls image by docker-cli.
// docker-cli has to have permission to download images from required repos.
func pullImage(ctx context.Context, image string) error {
	cmd := exec.Command("docker", "pull", image)
	if _, _, err := RunWithTimeout(ctx, cmd, time.Minute); err != nil {
		log.Printf("Pull image %q: failed with error %s", image, err)
		return errors.Annotate(err, "pull image").Err()
	}
	log.Printf("Pull image %q: successful pulled.", image)
	return nil
}

// CleanUp stops and removes the container with specified name.
func (d *Docker) CleanUp(ctx context.Context) error {
	if d == nil {
		log.Printf("Remote container: empty")
		return nil
	}
	// Use force to avoid any un-related issues.
	cmd := exec.Command("docker", "rm", "--force", d.ContainerName)
	out, _, err := RunWithTimeout(ctx, cmd, time.Minute)
	if err != nil {
		log.Printf("Remote container %q: failed with %s", d.ContainerName, err)
		return errors.Annotate(err, "remove container %q", d.ContainerName).Err()
	}
	log.Printf("Close %q: removed. Result: %s", d.ContainerName, out)
	return nil
}

// Start creates container and start it.
// Function uses `docker run` command to perform the action.
func (d *Docker) Start(ctx context.Context) error {
	out, err := d.runDockerImage(ctx)
	if err != nil {
		return errors.Annotate(err, "start %q", d.ContainerName).Err()
	}
	if d.Detach {
		d.containerID = strings.TrimSuffix(out, "\n")
		log.Printf("Start %q: container Id: %q.", d.ContainerName, d.containerID)
		if d.ServicePort > 0 {
			port, err := d.getPort(ctx)
			if err != nil {
				return errors.Annotate(err, "start %q", d.ContainerName).Err()
			}
			d.RunningPort = port
		}
	} else {
		log.Printf("Logs %q:\n%s", d.ContainerName, out)
	}
	return nil
}

func (d *Docker) runDockerImage(ctx context.Context) (string, error) {
	args := []string{"run"}
	if d.Detach {
		args = append(args, "-d")
	}
	args = append(args, "--name", d.ContainerName)
	if d.ServicePort > 0 {
		args = append(args, "-p", strconv.Itoa(d.ServicePort))
	}
	if len(d.Volumes) > 0 {
		args = append(args, "-v")
		args = append(args, d.Volumes...)
	}
	// Set to automatically remove the container when it exits.
	args = append(args, "--rm")
	args = append(args, d.pulledImage)
	if len(d.ExecCommand) > 0 {
		args = append(args, d.ExecCommand...)
	}
	log.Printf("Start image %q with args: %s", d.pulledImage, args)
	so, se, err := RunWithTimeout(ctx, exec.Command("docker", args...), time.Hour)
	log.Printf("Run Docker image %q: %s", d.ContainerName, so)
	if err != nil {
		return so, errors.Annotate(err, "run docker image: %s", se).Err()
	}
	return so, nil
}

func (d *Docker) getPort(ctx context.Context) (port string, err error) {
	cmd := exec.Command("docker", "port", d.ContainerName)
	result, se, err := RunWithTimeout(ctx, cmd, time.Minute)
	if err != nil {
		return "", errors.Annotate(err, "get port for %q: %s", d.containerID, se).Err()
	}
	log.Printf("Get port %q: %q.", d.containerID, result)
	re := regexp.MustCompile(".*/tcp -> 0.0.0.0:(.*)")
	match := re.FindAllStringSubmatch(result, 1)
	if len(match) > 0 && len(match[0]) > 1 {
		return strings.TrimSpace(match[0][1]), nil
	}
	return "", errors.Reason("get port %q: not found", d.containerID).Err()
}

// CreateImageName creates docker image name from repo-path and tag.
func CreateImageName(repoPath, tag string) string {
	return fmt.Sprintf("%s:%s", repoPath, tag)
}

// CreateImageNameFromDockerInfo creates docker image name from docker info.
//
// If info is empty then return empty name.
// If one of the fields empty then pick default value.
func CreateImageNameFromDockerInfo(di *api.DutInput_DockerImage, defaultRepoPath, defaultTag string) string {
	if di == nil {
		return ""
	}
	if di.GetRepositoryPath() == "" && di.GetTag() == "" {
		return ""
	}
	repoPath := di.GetRepositoryPath()
	if repoPath == "" {
		repoPath = defaultRepoPath
	}
	tag := di.GetTag()
	if tag == "" {
		tag = defaultTag
	}
	if repoPath == "" || tag == "" {
		panic("Default repository path or tag for docker image was not passed.")
	}
	return CreateImageName(repoPath, tag)
}

func RunWithTimeout(ctx context.Context, cmd *exec.Cmd, timeout time.Duration) (stdout string, stderr string, err error) {
	newCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cw := make(chan error, 1)
	var se, so bytes.Buffer
	cmd.Stderr = &se
	cmd.Stdout = &so
	defer func() {
		stdout = so.String()
		stderr = se.String()
	}()
	go func() {
		cw <- cmd.Run()
	}()
	select {
	case e := <-cw:
		err = errors.Annotate(e, "run with timeout %s", timeout).Err()
		return
	case <-newCtx.Done():
		err = errors.Reason("run with timeout %s: excited timeout", timeout).Err()
		return
	}
}
