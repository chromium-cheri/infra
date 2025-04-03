// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"google.golang.org/protobuf/types/known/anypb"

	longrunning "go.chromium.org/chromiumos/config/go/longrunning"
	api "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cros/recovery/docker"
)

const (
	DEFAULT_DEVBOARD_IMAGE = "gcr.io/satlab-images/gsc_dev_board:release"
	DEVBOARD_LOG_FILE      = "/var/log/devboardsvc_exec.log"
	PULL_CONTAINER         = "compose"
	START_TIMEOUT          = time.Minute
)

var (
	re_SERVER_STARTED = regexp.MustCompile(`: Server started`)

	//	: Server locked: Port:39999, Debugger:"205637655853", GSCSerial:"05003464-00033010", File:"/tmp/devboardd.13.lock".
	re_SERVER_PORT     = regexp.MustCompile(`: Server locked:.*Port:([0-9]+)`)
	re_SERVER_DEBUGGER = regexp.MustCompile(`: Server locked:.*Debugger:"([^"]+)"`)

	re_IMAGE_LS = regexp.MustCompile(`image::(.*?)::end`)
)

// StartServod start Docker servod container.
func (s *SatlabRpcServiceServer) StartDevboardService(ctx context.Context, in *api.StartDevboardServiceRequest) (*longrunning.Operation, error) {
	svc, err := createDevboardServiceFromRequest(ctx, in)

	err = svc.StartContainer(ctx)

	if err != nil {
		logging.Infof(ctx, "start devboard service fail:  %s\n", err)
		return nil, err
	}

	startRes := &api.StartDevboardServiceResponse{}
	startResAnypb, err := anypb.New(startRes)

	if err != nil {
		return nil, err
	}

	return &longrunning.Operation{
		Done: true,
		Result: &longrunning.Operation_Response{
			Response: startResAnypb,
		},
	}, nil
}

type devboardService struct {
	containerName  string
	containerImage string
	debug          bool
	testbedType    string
	gscSerial      string
	debuggerSerial string
	port           string
	dockerClient   docker.Client
}

func createDevboardServiceFromRequest(ctx context.Context, in *api.StartDevboardServiceRequest) (*devboardService, error) {
	result := devboardService{
		containerName:  in.GetContainerName(),
		containerImage: in.GetContainerImage(),
		testbedType:    in.GetTestbedType(),
		gscSerial:      in.GetGscSerial(),
		debuggerSerial: in.GetDebuggerSerial(),
		port:           in.GetServicePort(),
		debug:          in.GetDebug()}

	if result.containerImage == "" {
		result.containerImage = DEFAULT_DEVBOARD_IMAGE
	}

	return &result, nil
}

func (s *devboardService) initDockerClient(ctx context.Context) error {
	if s.dockerClient != nil {
		return nil
	}
	if c, err := docker.NewClient(ctx); err != nil {
		return fmt.Errorf("devboardService.initDockerClient: Fail to create docker client: %w", err)
	} else {
		s.dockerClient = c
		return nil
	}
}

func (s *devboardService) StartContainer(ctx context.Context) error {

	if err := s.initDockerClient(ctx); err != nil {
		return fmt.Errorf("devboardService.StartContainer: Failed to init docker client: %w", err)
	}

	s.removeContainer(ctx)

	if hasImage, err := s.hasServiceImage(ctx); err != nil {
		logging.Warningf(ctx, "devboardService.StartContainer: Unable to check if image exists: %w", err)
	} else if !hasImage {
		if err := s.pullServiceImage(ctx); err != nil {
			logging.Warningf(ctx, "devboardService.StartContainer: Unable to pull service image: %w", err)
		}
	}

	containerArgs := &docker.ContainerArgs{
		Detached:   true,
		Network:    "default_satlab",
		Privileged: true,
		ImageName:  s.containerImage,
		EnvVar:     s.generateEnvVars(),
		Exec:       s.getExecCmd(),
		Volumes:    s.generateVols(),
	}
	resp, err := s.dockerClient.Start(ctx, s.containerName, containerArgs, START_TIMEOUT)
	if err != nil {
		return err
	}
	if resp.ExitCode != 0 {
		return fmt.Errorf("devboardService.StartContainer: Exit code %d, Stdout %s, Stderr %", resp.ExitCode, resp.Stdout, resp.Stderr)
	}
	if err := s.waitUntilStarted(ctx); err != nil {
		return err
	}
	return nil
}

func (s *devboardService) removeContainer(ctx context.Context) {

	if err := s.dockerClient.Remove(ctx, s.containerName, true); err != nil {
		logging.Warningf(ctx, "devboardService.removeContainer: Failed to remove `%s`: %w\n", s.containerName, err)
	}
}

func (s *devboardService) imageLs(ctx context.Context) ([]string, error) {
	resp, err := s.execCommand(ctx, PULL_CONTAINER,
		"docker", "image", "ls", "--format=image::{{.Repository}}:{{.Tag}}::end")
	if err != nil {
		return nil, err
	}
	matches := re_IMAGE_LS.FindAllStringSubmatch(resp.Stdout, -1)
	var result []string
	for _, v := range matches {
		result = append(result, v[1])
	}
	return result, nil
}

func (s *devboardService) hasServiceImage(ctx context.Context) (bool, error) {
	images, err := s.imageLs(ctx)
	if err != nil {
		return false, err
	}
	for _, v := range images {
		if v == s.containerImage {
			return true, nil
		}
	}
	return false, nil
}

func (s *devboardService) pullServiceImage(ctx context.Context) error {
	resp, err := s.execCommand(ctx, PULL_CONTAINER, "docker", "pull", s.containerImage)
	if err != nil {
		return fmt.Errorf("devboardService.pullServiceImage: %w", err)
	}
	if resp.ExitCode != 0 {
		return fmt.Errorf("devboardService.pullServiceImage: exit %d stdout: %s stderr: %s", resp.ExitCode, resp.Stdout, resp.Stderr)
	} else {
		return nil
	}
}

// getExecCmd return the Docker container exec command for StartServodRequest.
func (s *devboardService) getExecCmd() []string {
	if s.debug {
		return []string{"tail", "-f", "/dev/null"}
	}
	return []string{"bash", "start_devboardsvc.sh"}
}

// generateVols return the array of mounting volumes for servod container.
func (s *devboardService) generateVols() []string {
	return []string{
		"/dev:/dev",
		fmt.Sprintf("%s_log:/var/log/", s.containerName),
	}
}

// generateVols returns the array of env vars for servod container from StartServodRequest.
func (s *devboardService) generateEnvVars() []string {
	return []string{
		fmt.Sprintf("DEVBOARDSVC_PORT=%s", s.port),
		fmt.Sprintf("GSC_SERIAL=%s", s.gscSerial),
		fmt.Sprintf("DEBUGGER_SERIAL=%s", s.debuggerSerial),
		fmt.Sprintf("TESTBED=%d", s.testbedType),
	}
}

func (s *devboardService) getTimeoutFromContext(ctx context.Context) time.Duration {
	timeout := 2 * time.Minute
	if deadline, ok := ctx.Deadline(); ok {
		timeout = deadline.Sub(time.Now())
	}
	return timeout
}

func (s *devboardService) waitUntilStarted(ctx context.Context) error {

	resp, err := s.execCommand(ctx, s.containerName, "head", "-n", "10", DEVBOARD_LOG_FILE)
	if err != nil {
		return fmt.Errorf("devboardService.waitUntilStarted: read log file %w", err)
	}
	if !re_SERVER_STARTED.MatchString(resp.Stdout) {
		logging.Errorf(ctx, "devboardService.waitUntilStarted, service log: %s", resp.Stdout)
		return fmt.Errorf("devboardService.waitUntilStarted: service not started")
	}

	if matches := re_SERVER_PORT.FindStringSubmatch(resp.Stdout); matches == nil {
		return nil
	} else {
		if s.port != "" && s.port != "0" {
			if s.port != matches[1] {
				return fmt.Errorf("devboardService.waitUntilStarted: unexpected port got %s, want %s", matches[1], s.port)
			}
		} else {
			s.port = matches[1]
		}
		logging.Infof(ctx, "devboardService.waitUntilStarted: service started at port %s", s.port)
		return nil
	}
}

func (s *devboardService) execCommand(ctx context.Context, container string, cmd ...string) (*docker.ExecResponse, error) {
	eReq := &docker.ExecRequest{
		Timeout: s.getTimeoutFromContext(ctx),
		Cmd:     cmd,
	}
	res, err := s.dockerClient.Exec(ctx, container, eReq)
	if err != nil {
		return nil, fmt.Errorf("devboardService: execCommand in %s %v: %w", container, cmd, err)
	}
	return res, nil
}
