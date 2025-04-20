// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/anypb"

	longrunning "go.chromium.org/chromiumos/config/go/longrunning"
	api "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cmd/shivas/utils"
	"go.chromium.org/infra/cros/recovery/docker"
	"go.chromium.org/infra/cros/satlab/common/services/ufs"
	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/servo/testing"
	ufsApi "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

const (
	DEFAULT_DEVBOARD_IMAGE    = "gcr.io/satlab-images/gsc_dev_board:release"
	DEVBOARD_LOG_FILE         = "/var/log/devboardsvc_exec.log"
	PULL_CONTAINER            = "compose"
	START_TIMEOUT             = 20 * time.Second
	DEVBOARD_CONTAINER_SUFFIX = "-gscdevboardsvc"
)

var (
	re_SERVER_STARTED = regexp.MustCompile(`: Server started`)
	re_SERVER_EXITED  = regexp.MustCompile(`Exit code:`)

	re_SERVER_PORT = regexp.MustCompile(`: Server locked:.*Port:([0-9]+)`)
	//re_SERVER_DEBUGGER = regexp.MustCompile(`: Server locked:.*Debugger:"([^"]+)"`)

	re_IMAGE_LS = regexp.MustCompile(`image::(.*?)::end`)

	devboardServicePools map[string]*api.StartDevboardServiceRequest

	tailCmd  = []string{"tail", "-f", "/dev/null"}
	startCmd = []string{"bash", "start_devboardsvc.sh"}
)

func init() {
	devboardServicePools = make(map[string]*api.StartDevboardServiceRequest)
	devboardServicePools[""] = &api.StartDevboardServiceRequest{
		TestbedType:    "",
		GscSerial:      "",
		DebuggerSerial: "",
		ServicePort:    "39999",
		ContainerImage: "gcr.io/satlab-images/gsc_dev_board:release",
		Debug:          true,
	}
	//TODO(b/401092644): Remove once devboards become 1st class DUTs.
	devboardServicePools["gscdevboard-dt_shield"] = &api.StartDevboardServiceRequest{
		TestbedType:    "dauntless_andreishield",
		GscSerial:      "1482903f-4c2ac261",
		DebuggerSerial: "205936743452",
		ServicePort:    "39999",
		ContainerImage: "gcr.io/satlab-images/gsc_dev_board:release",
		Debug:          true,
	}
	devboardServicePools["gscdevboard-dt_shield-gscqual"] = &api.StartDevboardServiceRequest{
		TestbedType:    "dauntless_andreishield",
		GscSerial:      "1482104e-4c2ac261",
		DebuggerSerial: "2059356F3236",
		ServicePort:    "39999",
		ContainerImage: "gcr.io/satlab-images/gsc_dev_board:release",
		Debug:          true,
	}
	devboardServicePools["gscdevboard-h1_shield"] = &api.StartDevboardServiceRequest{
		TestbedType:    "haven_shield",
		GscSerial:      "0701A002-91AC3132",
		DebuggerSerial: "2055355D3236",
		ServicePort:    "39999",
		ContainerImage: "gcr.io/satlab-images/gsc_dev_board:release",
		Debug:          true,
	}
	devboardServicePools["gscdevboard-ot_shield"] = &api.StartDevboardServiceRequest{
		TestbedType:    "opentitan_shield",
		GscSerial:      "05003464-00033010",
		DebuggerSerial: "205637655853",
		ServicePort:    "39999",
		ContainerImage: "gcr.io/satlab-images/gsc_dev_board:release",
		Debug:          true,
	}
}

// StartServod start Docker servod container.
func (s *SatlabRpcServiceServer) StartDevboardService(ctx context.Context, in *api.StartDevboardServiceRequest) (*longrunning.Operation, error) {
	svc, err := createDevboardServiceFromRequest(ctx, in, s.dev)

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
	dev            bool
}

func (s *devboardService) String() string {
	return fmt.Sprintf("%s::%s(%s)=>testbed:%s,debugger:%s,gsc:%s,debug:%v", s.containerName,
		s.port, s.containerImage, s.testbedType, s.debuggerSerial, s.gscSerial, s.debug)
}

func (s *devboardService) getDutPool(ctx context.Context) (string, error) {
	p := "devboardService.getDutPool"
	ufsCtx := utils.SetupContext(context.Background(), site.GetNamespace(""))

	var dutName string

	if s.containerName == "" {
		return "", fmt.Errorf("%s: empty ContainerName", p)
	} else {
		dutName = strings.TrimSuffix(s.containerName, DEVBOARD_CONTAINER_SUFFIX)
		if dutName == s.containerName {
			return "", fmt.Errorf("%s: container name does not end with %q: %s", p, DEVBOARD_CONTAINER_SUFFIX, s.containerName)
		}
		ufsClient, err := ufs.NewUFSClientWithDefaultOptions(ufsCtx, site.GetUFSService(s.dev))
		if err != nil {
			return "", fmt.Errorf("%s: error connecting to UFS: %w", p, err)
		}
		dut, err := ufsClient.GetMachineLSE(ufsCtx, &ufsApi.GetMachineLSERequest{
			Name: ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, dutName),
		})
		if err != nil {
			return "", fmt.Errorf("%s: error fetching DUT %s from UFS: %w", p, dutName, err)
		}
		pools := dut.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPools()
		if len(pools) == 0 {
			return "", nil
		} else {
			logging.Infof(ctx, "%s: Picking 1st pool %s from %d pools", p, pools[0], len(pools))
			return pools[0], nil
		}
	}
}

func createDevboardServiceFromRequest(ctx context.Context, in *api.StartDevboardServiceRequest, dev bool) (*devboardService, error) {
	p := "createDevboardServiceFromRequest"

	result := devboardService{
		containerName:  in.GetContainerName(),
		containerImage: in.GetContainerImage(),
		testbedType:    in.GetTestbedType(),
		gscSerial:      in.GetGscSerial(),
		debuggerSerial: in.GetDebuggerSerial(),
		port:           in.GetServicePort(),
		debug:          in.GetDebug(),
		dev:            dev,
	}

	var defaultReq *api.StartDevboardServiceRequest
	if pool, err := result.getDutPool(ctx); err != nil {
		logging.Infof(ctx, "%s: use default service params, could not get pool: %w", p, err)
		defaultReq = devboardServicePools[""]
	} else if req, ok := devboardServicePools[pool]; !ok {
		logging.Infof(ctx, "%s: use default service params, params for pool %q not found", p, pool)
		defaultReq = devboardServicePools[""]
	} else {
		logging.Infof(ctx, "%s: use service params for pool %q", p, pool)
		defaultReq = req
	}

	if result.containerName == "" {
		result.containerName = defaultReq.GetContainerName()
		logging.Infof(ctx, "%s: Using default containerName", p)
	}
	if result.containerImage == "" {
		result.containerImage = defaultReq.GetContainerImage()
		logging.Infof(ctx, "%s: Using default containerImage", p)
	}
	if result.testbedType == "" {
		result.testbedType = defaultReq.GetTestbedType()
		logging.Infof(ctx, "%s: Using default testbedType", p)
	}
	if result.gscSerial == "" {
		result.gscSerial = defaultReq.GetGscSerial()
		logging.Infof(ctx, "%s: Using default gscSerial", p)
	}
	if result.debuggerSerial == "" {
		result.debuggerSerial = defaultReq.GetDebuggerSerial()
		logging.Infof(ctx, "%s: Using default debuggerSerial", p)
	}
	if result.port == "" {
		result.port = defaultReq.GetServicePort()
		logging.Infof(ctx, "%s: Using default port", p)
	}

	if !result.debug {
		if defaultReq.GetDebug() {
			result.debug = true
			logging.Infof(ctx, "%s: Using default debug", p)
		}
	}

	logging.Infof(ctx, "%s: Created Devboard Service: %s", p, result.String())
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

	p := "devboardService.StartContainer"
	if err := s.initDockerClient(ctx); err != nil {
		return fmt.Errorf("%s: Failed to init docker client: %w", p, err)
	}

	s.removeContainer(ctx)

	if hasImage, err := s.hasServiceImage(ctx); err != nil {
		logging.Warningf(ctx, "%s: Unable to check if image exists: %w", p, err)
	} else if !hasImage {
		if err := s.pullServiceImage(ctx); err != nil {
			logging.Warningf(ctx, "%s: Unable to pull service image: %w", p, err)
		}
	} else {
		logging.Infof(ctx, "%s: Image exists: %s", p, s.containerImage)
	}

	var containerCmd []string
	if s.debug {
		containerCmd = tailCmd
	} else {
		containerCmd = startCmd
	}

	containerArgs := &docker.ContainerArgs{
		Detached:   true,
		Network:    "default_satlab",
		Privileged: true,
		ImageName:  s.containerImage,
		EnvVar:     s.generateEnvVars(),
		Exec:       containerCmd,
		Volumes:    s.generateVols(),
		SkipPull:   true,
	}

	resp, err := s.dockerClient.Start(ctx, s.containerName, containerArgs, 20*time.Second)
	if err != nil {
		return err
	}
	if resp.ExitCode != 0 {
		return fmt.Errorf("%s: Exit code %d, Stdout %s, Stderr %s", p, resp.ExitCode, resp.Stdout, resp.Stderr)
	}
	if s.debug {
		eReq := docker.ExecRequest{
			Cmd:     startCmd,
			Detach:  true,
			Timeout: 20 * time.Second,
		}
		_, err := s.dockerClient.Exec(ctx, s.containerName, &eReq)
		if err != nil {
			logging.Errorf(ctx, "%s: Exec %s error: %w", p, startCmd, err)
			return err
		}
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
	logging.Infof(ctx, "Pulling image %s from %s container", s.containerImage, PULL_CONTAINER)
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
		fmt.Sprintf("TESTBED=%s", s.testbedType),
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
	return testing.Poll(ctx, s.checkStarted,
		&testing.PollOptions{Timeout: START_TIMEOUT, Interval: 8 * time.Second})
}

func (s *devboardService) checkStarted(ctx context.Context) error {

	p := "devboardService.checkStarted"

	resp, err := s.execCommand(ctx, s.containerName, "head", "-n", "20", DEVBOARD_LOG_FILE)
	if err != nil {
		return fmt.Errorf("%s: read log file %w", p, err)
	}
	if re_SERVER_EXITED.MatchString(resp.Stdout) {
		logging.Debugf(ctx, "%s, service exited, log: %s", p, resp.Stdout)
		return testing.PollBreak(fmt.Errorf("%s: service exited: %s", p, resp.Stdout))
	}
	if !re_SERVER_STARTED.MatchString(resp.Stdout) {
		logging.Debugf(ctx, "%s, service not started, log: %s", p, resp.Stdout)
		return fmt.Errorf("%s: service not started: %s", p, resp.Stdout)
	}

	if matches := re_SERVER_PORT.FindStringSubmatch(resp.Stdout); matches == nil {
		return nil
	} else {
		if s.port != "" && s.port != "0" {
			if s.port != matches[1] {
				return testing.PollBreak(fmt.Errorf("%s: unexpected port got %s, want %s", p, matches[1], s.port))
			}
		} else {
			s.port = matches[1]
		}
		logging.Infof(ctx, "%s: service started at port %s", p, s.port)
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
