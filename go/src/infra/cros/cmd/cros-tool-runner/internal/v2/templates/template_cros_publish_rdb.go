// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package templates

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/oauth2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/prototext"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/luci/common/api/gitiles"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/cros-tool-runner/internal/v2/commands"

	gitiles_pb "go.chromium.org/luci/common/proto/gitiles"
	realms_config "go.chromium.org/luci/common/proto/realms"
)

const DockerRdbPublishLogsDir = "/tmp/rdb-publish/"
const DockerRdbPublishLuciContextDir = "/tmp/rdb-luci-context/"
const DockerRdbPublishServiceAcctsCredsDir = "/tmp/rdb-publish-service-creds/"
const DockerRdbLuciContextDir = "/tmp/rdb-luci-context/"
const DockerRdbPublishTestResultsDir = "/tmp/test/results" // Follows how cros_testexec stores test artifacts
const DockerRdbPublishPort = "43149"
const CrosTestDirPrefix = "cros-test-"

// Chrome internal Gitiles host
const ChromeInternalGitilesHost = "chrome-internal.googlesource.com"

// ChromeOS infra config project on Gitiles
const ChromeOSInfraConfigGitilesProject = "chromeos/infra/config"

// Main branch on Gitiles
const GitilesMainBranch = "main"

// Realm config file path in infra/config repo on Gitiles
const RealmConfigFilePath = "generated/realms.cfg"

const validRealmsFile = "/validRealms.txt"

const LuciContext = "LUCI_CONTEXT"

type crosRdbPublishProcessor struct {
	TemplateProcessor
	cmdExecutor                   cmdExecutor
	defaultServerPort             string // Default port used
	dockerArtifactDirName         string // Path on the docker where service put the logs by default
	dockerPublishLuciDirName      string // Path on the docker where publish src dir will be mounted to
	dockerServiceAcctCredsDirName string // Path on the docker where service accts dir will be mounted to
	dockerPublishSrcResultDirName string // Path on the docker where publish src result dir will be mounted to
}

func newCrosRdbPublishProcessor() *crosRdbPublishProcessor {
	return &crosRdbPublishProcessor{
		cmdExecutor:                   &commands.ContextualExecutor{},
		defaultServerPort:             DockerRdbPublishPort,
		dockerArtifactDirName:         DockerRdbPublishLogsDir,
		dockerPublishLuciDirName:      DockerRdbLuciContextDir,
		dockerServiceAcctCredsDirName: DockerRdbPublishServiceAcctsCredsDir,
		dockerPublishSrcResultDirName: DockerRdbPublishTestResultsDir,
	}
}

func (p *crosRdbPublishProcessor) Process(request *api.StartTemplatedContainerRequest) (*api.StartContainerRequest, error) {
	t := request.GetTemplate().GetCrosPublish()
	if t == nil {
		return nil, status.Error(codes.Internal, "unable to process")
	}

	volumes := []string{}
	envVars := []string{}

	err := writeValidRealmsToFile(context.Background(), request.ArtifactDir)
	if err != nil {
		return nil, err
	}

	volumes = append(volumes, fmt.Sprintf("%s:%s", request.GetArtifactDir(), p.dockerArtifactDirName))
	// Set LUCI_CONTEXT inside container
	if luciContextLoc, present := os.LookupEnv(LuciContext); present == true {
		luciContextParentDir := filepath.Dir(luciContextLoc)
		luciContextBase := filepath.Base(luciContextLoc)
		envVars = append(envVars, fmt.Sprintf("%s=%s", LuciContext, filepath.Join(p.dockerPublishLuciDirName, luciContextBase)))
		volumes = append(volumes, fmt.Sprintf("%s:%s", luciContextParentDir, p.dockerPublishLuciDirName))
	}
	if _, err := os.Stat(HostServiceAcctCredsDir); err == nil {
		volumes = append(volumes, fmt.Sprintf("%s:%s", HostServiceAcctCredsDir, p.dockerServiceAcctCredsDirName))
	}

	crosTestDir, err := common.FindDirWithPrefix(t.GetPublishSrcDir(), CrosTestDirPrefix)
	if err != nil {
		fmt.Printf("Error finding cros-test dir: %v", err)
	} else {
		// All test result artifacts will be in <src_artifact_dir>/cros-test/results.
		resultDir := filepath.Join(crosTestDir, "cros-test", "results")
		volumes = append(volumes, fmt.Sprintf("%s:%s", resultDir, p.dockerPublishSrcResultDirName))
	}

	// Add GCE Metadata Server env vars.
	envVars = append(envVars, gceMetadataEnvVars()...)

	port := portZero
	expose := make([]string, 0)
	if request.GetNetwork() != hostNetworkName {
		port = p.defaultServerPort
		expose = append(expose, port)
	}
	additionalOptions := &api.StartContainerRequest_Options{
		Network: request.Network,
		Expose:  expose,
		Volume:  volumes,
		Env:     envVars,
	}
	startCommand := []string{
		"rdb-publish",
		"server",
		"-port", port,
	}
	return &api.StartContainerRequest{Name: request.Name, ContainerImage: request.ContainerImage, AdditionalOptions: additionalOptions, StartCommand: startCommand}, nil
}

func (p *crosRdbPublishProcessor) discoverPort(request *api.StartTemplatedContainerRequest) (*api.Container_PortBinding, error) {
	// delegate to default impl, any template-specific logic should be implemented here.
	return defaultDiscoverPort(p.cmdExecutor, request)
}

func writeValidRealmsToFile(ctx context.Context, dir string) error {
	validRealms, err := getValidRealms(ctx)
	filepath := fmt.Sprintf("%s%s", dir, validRealmsFile)

	// Create the file
	file, err := os.Create(filepath)
	if err != nil {
		return status.Error(codes.Internal, "unable to create token file for vm provision")
	}
	defer file.Close()

	// Write each key-value pair to the file
	for key, value := range validRealms {
		_, err := file.WriteString(fmt.Sprintf("%s: %t\n", key, value))
		if err != nil {
			return fmt.Errorf("failed to write to file: %w", err)
		}
	}
	return nil
}

// getValidRealms gets the full list of valid realms from the ChromeOS infra config
// file on the gitiles.
func getValidRealms(ctx context.Context) (map[string]bool, error) {
	tokenSource, err := generateAuthToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token from gcloud auth cmd for rdb publish: %w", err)
	}

	// Reads the realm config file from the infra/config repo on Gitiles.
	client := oauth2.NewClient(ctx, tokenSource)
	gitilesClient, err := gitiles.NewRESTClient(client, ChromeInternalGitilesHost, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create gitiles client: %w", err)
	}

	req := &gitiles_pb.DownloadFileRequest{
		Project:    ChromeOSInfraConfigGitilesProject,
		Committish: GitilesMainBranch,
		Path:       RealmConfigFilePath,
	}
	resp, err := gitilesClient.DownloadFile(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get the realm config file due to the error: %w", err)
	}

	realmsConfig := &realms_config.RealmsCfg{}
	if err = prototext.Unmarshal([]byte(resp.GetContents()), realmsConfig); err != nil {
		return nil, fmt.Errorf("failed to unmarshal the realm config file due to the error: %w", err)
	}

	validRealms := make(map[string]bool, len(realmsConfig.Realms))
	for _, realm := range realmsConfig.Realms {
		if realm.Name != "" {
			validRealms[realm.Name] = true
		}
	}
	return validRealms, nil

}

// generateAuthToken generates auth token required to read chrome-internal reals.cfg
func generateAuthToken(ctx context.Context) (oauth2.TokenSource, error) {
	//execute gcloud command to generate gcloud auth print-access-token
	gcloudcmd := &commands.GcloudAuthTokenPrint{}
	token, _, err := gcloudcmd.Execute(ctx)
	if err != nil {
		return nil, err
	}
	tokenContent := oauth2.Token{AccessToken: strings.TrimSpace(token)}
	return oauth2.StaticTokenSource(&tokenContent), nil

}
