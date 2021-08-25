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
func (d *Docker) PullImage() (err error) {
	if d.RequiredImageTag != "" {
		d.pulledImage = fmt.Sprintf("%s:%s", d.RepoPath, d.RequiredImageTag)
		// First try target version.
		if err = pullImage(d.pulledImage); err == nil {
			return nil
		}
	}
	if d.DefaultImageTag != "" {
		d.pulledImage = fmt.Sprintf("%s:%s", d.RepoPath, d.DefaultImageTag)
		if err = pullImage(d.pulledImage); err == nil {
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
	log.Printf(cmd.String())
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
func (d *Docker) Start() error {
	args := []string{"run", "--name", d.ContainerName}
	if d.Detach {
		args = append(args, "-d")
	}
	if d.ServicePort > 0 {
		args = append(args, "-p", strconv.Itoa(d.ServicePort))
	}
	if len(d.Volumes) > 0 {
		args = append(args, "-v")
		args = append(args, d.Volumes...)
	}
	args = append(args, d.pulledImage)
	if len(d.ExecCommand) > 0 {
		args = append(args, d.ExecCommand...)
	}
	log.Printf("Start image %q with args: %s", d.pulledImage, args)
	cmd := exec.Command("docker", args...)
	var e, out bytes.Buffer
	cmd.Stderr = &e
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		log.Printf("Start %q: failed with %s", d.ContainerName, e.String())
		log.Printf("Stdout %q:\n%q", d.ContainerName, out.String())
		return errors.Annotate(err, "start %q", d.ContainerName).Err()
	}
	if d.Detach {
		d.containerID = strings.TrimSuffix(out.String(), "\n")
		log.Printf("Start %q: received container Id %q", d.ContainerName, d.containerID)
		if d.ServicePort > 0 {
			port, err := d.containerPort()
			if err != nil {
				log.Printf("Start %q: failed with %s", d.ContainerName, err)
				return errors.Annotate(err, "start %q", d.ContainerName).Err()
			}
			d.RunningPort = port
		}
	} else {
		log.Printf("Logs %q:\n%q", d.ContainerName, out.String())
	}
	return nil
}

func (d *Docker) containerPort() (port string, err error) {
	cmd := exec.Command("docker", "port", d.ContainerName)
	var e, out bytes.Buffer
	cmd.Stderr = &e
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		log.Printf("Get container port %q: failed with %s", d.containerID, err)
		return "", errors.Annotate(err, "get container %q port", d.containerID).Err()
	}
	result := out.String()
	log.Printf("Get container port %q: result %q", d.containerID, result)
	re := regexp.MustCompile(".*/tcp -> 0.0.0.0:(.*)")
	match := re.FindAllStringSubmatch(result, 1)
	if len(match) > 0 && len(match[0]) > 1 {
		return strings.TrimSpace(match[0][1]), nil
	}
	return "", errors.Reason("get container %q port: not found", d.containerID).Err()
}
