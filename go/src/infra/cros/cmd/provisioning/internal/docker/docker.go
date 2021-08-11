// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package docker provide abstaraction to pull/start/stop/remove docker image.
// Package uses docker-cli from running host.
package docker

import (
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"go.chromium.org/luci/common/errors"
)

// docker holds data to perform docker manipulations.
type Docker struct {
	// Path to repository for the image.
	RepoPath         string
	RequiredImageTag string
	// DefaultImageTag used when fail to pull image with required tag.
	DefaultImageTag string
	// ServicePort tells which port need to bing bind from docker to the host.
	// Bind is always to the first free port.
	ServicePort int
	// ContainerName provides name need to be assigned to the container.
	ContainerName string
	// ExecCommand tells if we need run special command when we start container.
	ExecCommand []string

	// Image pulled.
	image       string
	containerID string
	// RunningAddr tells what is the new name of service running in the docker.
	// Example: dut-service-dut1:9191.
	RunningAddr string
	runningPort string
}

// PullImage pulls docker image.
// The first we try to pull with required tag and if fail then use default tag. Image with default tag always present in repo.
func (d *Docker) PullImage() (err error) {
	if d.RequiredImageTag != "" {
		d.image = fmt.Sprintf("%s:%s", d.RepoPath, d.RequiredImageTag)
		// First try target version.
		if err = pullImage(d.image); err == nil {
			return nil
		}
	}
	if d.DefaultImageTag != "" {
		d.image = fmt.Sprintf("%s:%s", d.RepoPath, d.DefaultImageTag)
		if err = pullImage(d.image); err == nil {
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
func pullImage(image string) error {
	cmd := exec.Command("docker", "pull", image)
	var e, out bytes.Buffer
	cmd.Stderr = &e
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		log.Printf("Pull image %q: failed with error %s", image, err)
		return errors.Annotate(err, "pull image").Err()
	}
	log.Printf("Pull image %q: successful pulled.", image)
	return nil
}

// CleanUp stops and removes the container with specified name.
func (d *Docker) CleanUp() error {
	//Use force to avoid any un-related issues
	cmd := exec.Command("docker", "rm", "--force", d.ContainerName)
	var e, out bytes.Buffer
	cmd.Stderr = &e
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		log.Printf("Remote container %q: failed with %s", d.ContainerName, err)
		return errors.Annotate(err, "remove container %q", d.ContainerName).Err()
	}
	log.Printf("Close %q: removed. Result: %s", d.ContainerName, out.String())
	return nil
}

// Start creates container and start it.
// Function uses `docker run` command to perform the action.
func (d *Docker) Start() (err error) {
	if err := d.runImage(); err != nil {
		return errors.Annotate(err, "start").Err()
	}
	d.runningPort, err = getContainerPort(d.containerID)
	if err != nil {
		return errors.Annotate(err, "start").Err()
	}
	d.RunningAddr = fmt.Sprintf("%s:%s", d.ContainerName, d.runningPort)
	return nil
}

func (d *Docker) runImage() error {
	args := []string{"run", "-d", "--name", d.ContainerName}
	if d.ServicePort > 0 {
		args = append(args, "-p", strconv.Itoa(d.ServicePort))
	}
	args = append(args, d.image)
	if len(d.ExecCommand) > 0 {
		args = append(args, d.ExecCommand...)
	}
	log.Printf("Run docker with args: %s", args)
	cmd := exec.Command("docker", args...)
	var e, out bytes.Buffer
	cmd.Stderr = &e
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		log.Printf("Run image %q: failed with %s", d.image, err)
		return errors.Annotate(err, "run image").Err()
	}
	d.containerID = strings.TrimSuffix(out.String(), "\n")
	log.Printf("Run image %q: container Id %q", d.image, d.containerID)
	return nil
}

// getContainerPort read bind port for the container.
func getContainerPort(containerId string) (port string, err error) {
	cmd := exec.Command("docker", "port", containerId)
	var e, out bytes.Buffer
	cmd.Stderr = &e
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		log.Printf("Get container port %q: failed with %s", containerId, e.String())
		return "", errors.Annotate(err, "get container %q port", containerId).Err()
	}
	result := out.String()
	log.Printf("Get container port %q: result %q", containerId, result)
	re := regexp.MustCompile(".*/tcp -> 0.0.0.0:(.*)")
	match := re.FindAllStringSubmatch(result, 1)
	if len(match) > 0 && len(match[0]) > 1 {
		return strings.TrimSpace(match[0][1]), nil
	}
	fmt.Println(match[0][1])
	return "", errors.Reason("get container %q port: not found", containerId).Err()
}

// PrintAll print all running instances.
// Only for debug perpose.
func PrintAll() error {
	cmd := exec.Command("docker", "ps")
	var e, out bytes.Buffer
	cmd.Stderr = &e
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return errors.Annotate(err, "print all").Err()
	}
	log.Printf("Running dockers:\n%s\n", out.String())
	return nil
}
