// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"infra/cros/cmd/cros_test_runner/common"
	"io"
	"log"
	"os"
	"os/exec"

	_go "go.chromium.org/chromiumos/config/go"
	buildapi "go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	tpcommon "go.chromium.org/chromiumos/infra/proto/go/test_platform/common"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/grpc"
)

const (
	DockerKeyFileLocation = "/usr/local/google/home/azrahman/chromiumos/infra/infra/go/src/infra/cros/cmd/cros_test_runner/keyfile.json"
	HostName              = "localhost"
	LogPath               = "/usr/local/google/home/azrahman/chromiumos/infra/infra/go/src/infra/cros/cmd/cros_test_runner/logs"
	InputFileName         = "in.json"
	CTRRServiceAddress    = "localhost:1130"
	CtrCipdVersion        = "prod"
	ChromeOsImage         = "gs://chromeos-image-archive/drallion-postsubmit/R113-15381.0.0-79309-8786679618294436817"
	Board                 = "drallion"
	CtrrPath              = "/usr/local/google/home/azrahman/chromiumos/infra/infra/go/src/infra/cros/cmd/cros_test_runner/cros_test_runner"
	CtrrPort              = "1130"
)

func main() {
	ctx := context.Background()
	args := os.Args
	// Start server
	if len(args) > 1 && args[1] == "s" {
		StartServer(ctx)
		return
	}
	// Or else connect and invoke the grpc endpoint
	ctrrClient, err := ConnectToServer(ctx)
	if err != nil {
		return
	}

	// Construct request
	request := &skylab_test_runner.ExecuteRequest{CtrCipdVersion: CtrCipdVersion,
		CftTestRequest: &skylab_test_runner.CFTTestRequest{
			TestSuites: []*api.TestSuite{
				{Name: "tast",
					Spec: &api.TestSuite_TestCaseIds{
						TestCaseIds: &api.TestCaseIdList{
							TestCaseIds: []*api.TestCase_Id{
								{Value: "tauto.stub_ServerToClientPass"}}}}}},
			ContainerMetadata: getContainerMetadata(),
			PrimaryDut: &skylab_test_runner.CFTTestRequest_Device{
				ProvisionState: &api.ProvisionState{
					SystemImage: &api.ProvisionState_SystemImage{
						SystemImagePath: &_go.StoragePath{
							HostType: _go.StoragePath_GS, Path: ChromeOsImage}}},
				ContainerMetadataKey: Board},
			RunViaTrv2: true,
			StepsConfig: &tpcommon.CftStepsConfig{
				ConfigType: &tpcommon.CftStepsConfig_HwTestConfig{
					HwTestConfig: &tpcommon.HwTestConfig{
						SkipLoadingDutTopology: true,
						//SkipProvision:          true,
						SkipAllResultPublish: true}}},
		},
	}
	// grpc invocation
	resp, err := ctrrClient.Execute(ctx, request, grpc.EmptyCallOption{})
	if err != nil {
		log.Printf("execute err: %s", err)
	}

	log.Printf("resp: %q\n", resp)
}

func ConnectToServer(ctx context.Context) (skylab_test_runner.CrosTestRunnerServiceClient, error) {
	// connect
	conn, err := common.ConnectWithService(ctx, CTRRServiceAddress)
	if err != nil {
		log.Printf("Error during connecting to ctr server: %s", err)
		return nil, err
	}

	// Construct client
	ctrrClient := skylab_test_runner.NewCrosTestRunnerServiceClient(conn)
	if ctrrClient == nil {
		log.Printf("client is nil")
		return nil, fmt.Errorf("client is nil")
	}

	return ctrrClient, nil
}

func getContainerMetadata() *buildapi.ContainerMetadata {
	repo := &buildapi.GcrRepository{
		Hostname: "us-docker.pkg.dev",
		Project:  "cros-registry/test-services",
	}
	tags := []string{
		"drallion-postsubmit.R113-15381.0.0-79309-8786679618294436817",
	}
	cont := &buildapi.ContainerMetadata{
		Containers: map[string]*buildapi.ContainerImageMap{
			Board: {
				Images: map[string]*buildapi.ContainerImageInfo{
					"cros-dut": {
						Digest:     "sha256:7ddeb1448d2962baca3a1e44e54d776c71afd7edd3cbc84ca2bdb77caffcc243",
						Name:       "cros-dut",
						Repository: repo,
						Tags:       tags,
					},
					"cros-provision": {
						Digest:     "sha256:4b076d49bcd6aeec7adf58d43bedd4593726f4c6b8c5cec42b32a2dd5e1150fa",
						Name:       "cros-provision",
						Repository: repo,
						Tags:       tags,
					},
					"cros-test": {
						Digest:     "sha256:43b16dc8f1cc8e5cd66ef26f57849f07b93562c32eb03b92f4597919249a9922",
						Name:       "cros-test",
						Repository: repo,
						Tags:       tags,
					},
				},
			},
		},
	}

	return cont

}

func StartServer(ctx context.Context) {
	// Write server input file
	req := &skylab_test_runner.CrosTestRunnerServerStartRequest{
		DockerKeyFileLocation: DockerKeyFileLocation,
		HostName:              HostName,
		DutTopology: &labapi.DutTopology{Duts: []*labapi.Dut{
			{
				Id: &labapi.Dut_Id{Value: HostName},
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						Ssh: &labapi.IpEndpoint{
							Address: "localhost", Port: 2222}}},
				CacheServer: &labapi.CacheServer{Address: &labapi.IpEndpoint{Address: "localhost", Port: 7450}}},
		}},
	}

	inputFilePath, err := common.WriteProtoToJsonFile(
		ctx,
		LogPath,
		InputFileName,
		req)

	if err != nil {
		log.Printf("error while writing input file: %s", err)
	}

	// Start the server
	StartCTRRServer(ctx, inputFilePath)
}

func StartCTRRServer(ctx context.Context, inputFilePath string) error {

	// Start the server preserving provided environment vars.
	writer := log.Writer()
	cmdArgs := []string{}
	// if len(ctr.EnvVarsToPreserve) > 0 {
	// 	cmdArgs = append(cmdArgs, fmt.Sprintf(
	// 		"--preserve-env=%s",
	// 		strings.Join(ctr.EnvVarsToPreserve, ","),
	// 	))
	// }
	cmdArgs = append(cmdArgs, CtrrPath, "server", "--port", CtrrPort, "--input", inputFilePath, "--export-metadata", LogPath, "--log-path", LogPath)
	logging.Infof(ctx, "Starting CTRR server...")

	cmd := exec.CommandContext(ctx, "sudo", cmdArgs...)
	err := RunCommandWithCustomWriter(ctx, cmd, "ctrr-start", writer)
	if err != nil {
		log.Printf("err while starting server: %s", err)
	}

	return nil
}

func RunCommandWithCustomWriter(ctx context.Context, cmd *exec.Cmd, cmdName string, writer io.Writer) error {
	cmd.Stdout = writer
	cmd.Stderr = writer

	logging.Infof(ctx, "Run cmd: %q", cmd)
	err := cmd.Run()
	if err != nil {
		logging.Infof(ctx, "error found with cmd: %q: %s", cmd, err)
	}

	return err
}
