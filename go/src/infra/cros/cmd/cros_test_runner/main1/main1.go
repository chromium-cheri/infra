// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"

	"infra/cros/cmd/cros_test_runner/execute"
	"infra/cros/cmd/cros_test_runner/internal/cmds"
	"infra/cros/cmd/cros_test_runner/internal/runner"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner/steps"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

func main() {
	test := true
	startCTFContainer := true
	callTestFinder := true
	ctx := context.Background()

	if test {
		ctr := runner.CrosToolRunner{CtrPath: "./cros-tool-runner", IsInitialized: true}
		//ctrClient, err := StartAndConnectToCtrService(ctx, "[::]:8082")
		err := ctr.StartCTRServer(ctx)
		log.Printf("123")
		if err != nil {
			log.Fatalf("error while starting ctr server: %s", err.Error())
		}
		ctrClient, err := ctr.ConnectToCTRServer(ctx, "[::]:8082")
		if err != nil {
			log.Fatalf("error while connecting to ctr server: %s", err.Error())
		}
		if startCTFContainer {
			testFinderContainer := cmds.Container{ContainerImage: "us-docker.pkg.dev/cros-registry/test-services/cros-test-finder:8800811107183990657"}
			err := cmds.StartTestFinderContainer(ctx, ctr, testFinderContainer)
			if err != nil {
				log.Fatalf("starting test finder container failed: %s", err.Error())
			}
		}
		if callTestFinder {
			ctfClient, err := cmds.ConnectToTestFinderService(ctx, "[::]:8010")
			if err != nil {
				log.Printf("error during connecting to test-finder service: %s", err.Error())
			}
			err = cmds.FindTests(ctx, ctfClient, nil)
			if err != nil {
				log.Printf("error during starting test-finder container: %s", err.Error())
			}
		}

		err = ctr.StopCTRServer(ctx, ctrClient)
		if err != nil {
			log.Fatalf("error during CTR shutdown: %s", err.Error())
		}

	} else {
		input := &steps.RunTestsRequest{}
		var writeOutputProps func(*steps.RunTestsResponse)
		var mergeOutputProps func(*steps.RunTestsResponse)

		build.Main(input, &writeOutputProps, &mergeOutputProps,
			func(ctx context.Context, args []string, st *build.State) error {
				logging.Infof(ctx, "have input %v", input)
				execute.Run(ctx, input.CftTestRequest)
				// actual build code here, build is already Start'd
				// input was parsed from build.Input.Properties
				writeOutputProps(&steps.RunTestsResponse{ErrorSummaryMarkdown: "winning!"})
				return nil // will mark the Build as SUCCESS
			},
		)
	}
}

func ConnectToTestFinderService(ctx context.Context, serverAddress string) (api.TestFinderServiceClient, error) {
	// Connect with Test-finder service
	conn, err := ConnectWithService(ctx, serverAddress)
	if err != nil {
		log.Printf("error during connecting with TF server: %s", err.Error())
		return nil, err
	}
	log.Printf("Connected with TF service")

	ctfClient := api.NewTestFinderServiceClient(conn)
	if ctfClient == nil {
		log.Fatal("TestFinderServiceClient is nil")
	}
	return ctfClient, nil

}

func StopCTRServer(ctx context.Context, ctrClient api.CrosToolRunnerContainerServiceClient) error {
	req := api.ShutdownRequest{}
	resp, err := ctrClient.Shutdown(ctx, &req, grpc.EmptyCallOption{})
	if err != nil {
		return errors.Annotate(err, "error during shutting down CTR server").Err()
	}
	log.Printf("CTR shutdown resp: %s", resp)
	return nil
}

// func StopCTFServer(ctx context.Context, ctrClient api.CrosToolRunnerContainerServiceClient) error {
// 	req := api.ShutdownRequest{}
// 	resp, err := ctrClient.StopContainer(ctx, &req, grpc.EmptyCallOption{})
// 	if err != nil {
// 		return errors.Annotate(err, "error during shutting down CTR server").Err()
// 	}
// 	log.Printf("CTR shutdown resp: %s", resp)
// 	return nil
// }

func FindTests(ctx context.Context, ctfClient api.TestFinderServiceClient) error {
	// inputFilePath, err := CreateTestFinderInputFile(ctx)
	// if err != nil {
	// 	return errors.Annotate(err, "error during creating test-finder request").Err()
	// }

	testFinderInput := api.CrosTestFinderRequest{
		TestSuites: []*api.TestSuite{
			{
				Name: "bvt-tast-cq",
				Spec: &api.TestSuite_TestCaseTagCriteria_{
					TestCaseTagCriteria: &api.TestSuite_TestCaseTagCriteria{
						Tags:        []string{"group:mainline"},
						TagExcludes: []string{"informational", "dep:chrome", "dep:plugin_vm"},
					},
				},
			},
		},
	}

	resp, err := ctfClient.FindTests(ctx, &testFinderInput, grpc.EmptyCallOption{})
	if err != nil {
		return err
	}
	log.Printf("ctf resp: %s", resp)
	return nil
}

func StartCTR(ctx context.Context) {
	// Start the server
	err := RunCtrServer(ctx, "./cros-tool-runner")
	if err != nil {
		log.Printf("error during running ctr server: %s", err.Error())
	}
}

func StartAndConnectToCtrService(ctx context.Context, serverAddress string) (api.CrosToolRunnerContainerServiceClient, error) {
	// start
	StartCTR(ctx)

	// connect
	conn, err := ConnectWithService(ctx, serverAddress)
	if err != nil {
		log.Printf("error during connecting with ctr server: %s", err.Error())
		return nil, err
	}
	log.Printf("Connected with Ctr service")

	// ctrClient := api.NewCrosToolRunnerContainerServiceClient(conn)
	ctrClient := api.NewCrosToolRunnerContainerServiceClient(conn)
	if ctrClient == nil {
		log.Fatal("CrosToolRunnerContainerServiceClient is nil")
	}

	return ctrClient, nil
}

func StartTestFinderContainer(ctx context.Context, ctrClient api.CrosToolRunnerContainerServiceClient) error {
	//inputFilePath, err := CreateTestFinderInputFile(ctx)
	// _, err := CreateTestFinderInputFile(ctx)
	// if err != nil {
	// 	return errors.Annotate(err, "error during creating test-finder request").Err()
	// }

	containerName := "tf"
	volumes := []string{
		fmt.Sprintf("%s:%s", "/usr/local/google/home/azrahman/chromiumos/infra/infra/go/src/infra/cros/cmd/cros_test_runner", "/tmp/test/cros-test-finder"),
		//fmt.Sprintf("%s:%s", "./", "/tmp/test/results"),
	}
	additionalOptions := &api.StartContainerRequest_Options{
		Network: "host",
		Expose:  []string{},
		Volume:  volumes,
	}
	//startCmd := []string{"cros-test-finder", "-input", inputFilePath}
	startCmd := []string{"cros-test-finder", "server"}
	req := api.StartContainerRequest{Name: containerName, ContainerImage: "us-docker.pkg.dev/cros-registry/test-services/cros-test-finder:8800811107183990657", StartCommand: startCmd, AdditionalOptions: additionalOptions}

	err := StartContainer(ctx, ctrClient, req)
	if err != nil {
		log.Printf("error during starting test-finder container: %s", err.Error())
		return errors.Annotate(err, "error duing starting test-finder container").Err()
	}
	return nil
}

// MakeTempDir creates a temp directory at parentDirPath
func MakeTempDir(ctx context.Context, parentDirPath string, newDirName string) (string, error) {
	newDirPath, err := os.MkdirTemp(parentDirPath, newDirName)
	if err != nil {
		return "", fmt.Errorf("error during creating temp dir %q: %s", newDirName, err.Error())
	}
	return newDirPath, nil
}

// WriteProtoToJsonFile writes the provided proto to a json file
func WriteProtoToJsonFile(ctx context.Context, dirPath string, fileName string, inputProto proto.Message) (string, error) {
	protoFilePath := path.Join(dirPath, fileName)
	f, err := os.Create(protoFilePath)
	if err != nil {
		return "", fmt.Errorf("error during creating file %q: %s", fileName, err.Error())
	}
	defer f.Close()

	bytes, err := protojson.Marshal(inputProto)
	if err != nil {
		return "", fmt.Errorf("error during marshalling proto for %q: %s", fileName, err.Error())
	}

	_, err = f.Write(bytes)
	if err != nil {
		return "", fmt.Errorf("error during writing proto to file %q: %s", fileName, err.Error())
	}

	log.Printf("proto successfully written to file: %s", bytes)

	err = f.Close()
	if err != nil {
		return "", fmt.Errorf("error during closing file %q: %s", fileName, err.Error())
	}

	return protoFilePath, nil
}

func CreateTestFinderInputFile(ctx context.Context) (string, error) {
	testFinderInput := api.CrosToolRunnerTestFinderRequest{
		TestSuites: []*api.TestSuite{
			{
				Name: "bvt-tast-cq",
				Spec: &api.TestSuite_TestCaseTagCriteria_{
					TestCaseTagCriteria: &api.TestSuite_TestCaseTagCriteria{
						Tags:        []string{"group:mainline"},
						TagExcludes: []string{"informational", "dep:chrome", "dep:plugin_vm"},
					},
				},
			},
		},
		ArtifactDir:          "./",
		ContainerMetadataKey: "kevin",
	}

	tempDir, err := MakeTempDir(ctx, "./", "test-finder-dir")
	if err != nil {
		return "", errors.Annotate(err, "error during creating temp dir").Err()
	}
	inputFilePath, err := WriteProtoToJsonFile(ctx, tempDir, "input.json", &testFinderInput)
	if err != nil {
		return "", errors.Annotate(err, "error during writing input to json file").Err()
	}

	return inputFilePath, nil
}

func StartContainer(ctx context.Context, ctrClient api.CrosToolRunnerContainerServiceClient, startContainerReq api.StartContainerRequest) error {

	resp, err := ctrClient.StartContainer(ctx, &startContainerReq, grpc.EmptyCallOption{})
	if err != nil {
		return errors.Annotate(err, "error during starting container").Err()
	}
	log.Printf("Successfully started container")
	log.Printf("Resp recieved: %s", resp.String())
	return nil
}

func GetGrpcDialOpts(ctx context.Context) []grpc.DialOption {
	opts := []grpc.DialOption{
		grpc.WithBlock(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	return opts
}

func ConnectWithService(ctx context.Context, serverAddress string) (*grpc.ClientConn, error) {
	conn, err := grpc.Dial(serverAddress, GetGrpcDialOpts(ctx)...)
	if err != nil {
		log.Printf("error during connecting to service: %s", err.Error())
		return nil, fmt.Errorf("error during connecting to service: %s", err.Error())
	}

	return conn, nil
}

func RunCtrServer(ctx context.Context, ctrExecutablePath string) error {
	cmd := exec.CommandContext(ctx, ctrExecutablePath, "server")
	_, _, err := RunCommand(ctx, cmd, "ctr-start", nil, false)
	if err != nil {
		return fmt.Errorf("error during ctr-start command: %s", err.Error())
	}
	return nil
}

// RunCommand supports running any cli command
func RunCommand(ctx context.Context, cmd *exec.Cmd, cmdName string, input proto.Message, block bool) (stdout string, stderr string, err error) {
	var se, so bytes.Buffer
	cmd.Stderr = &se
	cmd.Stdout = &so
	if input != nil {
		marshalOps := prototext.MarshalOptions{Multiline: true, Indent: "  "}
		printableInput, err := marshalOps.Marshal(input)
		if err != nil {
			log.Printf("error while marshaling input: %s", err.Error())
			return "", "", fmt.Errorf("error while marshaling input for cmd %s: %s", cmdName, err.Error())
		}
		log.Printf("input for cmd %q: %s", cmdName, string(printableInput))
		cmd.Stdin = bytes.NewReader(printableInput)
	}
	defer func() {
		stdout = so.String()
		stderr = se.String()
		logOutputs(cmdName, stdout, stderr)
	}()

	log.Printf("Run cmd: %q", cmd)
	if block {
		err = cmd.Run()
	} else {
		err = cmd.Start()
	}

	if err != nil {
		log.Printf("error found with cmd: %q: %s", cmd, err)
	}
	return
}

// logOutputs logs cmd stdout and stderr
func logOutputs(cmdName string, stdout string, stderr string) {
	if stdout != "" {
		log.Printf("#### stdout from %q start ####\n", cmdName)
		log.Print(stdout)
		log.Printf("#### stdout from %q end ####\n", cmdName)
	}
	if stderr != "" {
		log.Printf("#### stderr from %q start ####\n", cmdName)
		log.Print(stderr)
		log.Printf("#### stderr from %q end ####\n", cmdName)
	}
}
