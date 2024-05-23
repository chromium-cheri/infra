// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executors

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"go.chromium.org/chromiumos/config/go/test/api"
	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/cros_test_runner/internal/commands"
)

// PostProcessExecutor represents executor for all post-process related commands.
type PostProcessExecutor struct {
	*interfaces.AbstractExecutor

	Container                interfaces.ContainerInterface
	PostProcessServiceClient testapi.PostTestServiceClient
	ServerAddress            string
}

func NewPostProcessExecutor(container interfaces.ContainerInterface) *PostProcessExecutor {
	absExec := interfaces.NewAbstractExecutor(PostProcessExecutorType)
	return &PostProcessExecutor{AbstractExecutor: absExec, Container: container}
}

func (ex *PostProcessExecutor) ExecuteCommand(
	ctx context.Context,
	cmdInterface interfaces.CommandInterface) error {

	switch cmd := cmdInterface.(type) {
	case *commands.PostProcessServiceStartCmd:
		return ex.postProcessStartCommandExecution(ctx, cmd)
	case *commands.PostProcessRunActivitiesCmd:
		return ex.postProcessRunActivitiesCommandExecution(ctx, cmd)
	default:
		return fmt.Errorf(
			"Command type %s is not supported by %s executor type!",
			cmd.GetCommandType(),
			ex.GetExecutorType())
	}
}

// PostProcessExecutor executes the post process start command.
func (ex *PostProcessExecutor) postProcessStartCommandExecution(
	ctx context.Context,
	cmd *commands.PostProcessServiceStartCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "Post process service start")
	defer func() { step.End(err) }()

	var addnEnvironment []string
	if hostname := os.Getenv("DRONE_AGENT_HIVE"); hostname != "" {
		addnEnvironment = append(addnEnvironment, fmt.Sprintf("POST_PROCESS_HOSTNAME=%s", hostname))
	}

	postProcessClient, err := ex.Start(
		ctx,
		&api.Template{
			Container: &api.Template_Generic{
				Generic: &api.GenericTemplate{
					BinaryName:        "post-process",
					DockerArtifactDir: "/tmp/post-process",
					BinaryArgs:        []string{"server", "--port", "0"},
					AdditionalVolumes: []string{},
					Env:               addnEnvironment,
				},
			},
		})
	logErr := common.WriteContainerLogToStepLog(ctx, ex.Container, step, "post-process log")
	if err != nil {
		return errors.Annotate(err, "Start post-process cmd err: ").Err()
	}
	if logErr != nil {
		logging.Infof(ctx, "error during writing post-process log contents: %s", err)
	}

	ex.PostProcessServiceClient = postProcessClient
	return err
}

// Start starts the post-process server.
func (ex *PostProcessExecutor) Start(
	ctx context.Context,
	template *api.Template) (testapi.PostTestServiceClient, error) {
	if template == nil {
		return nil, fmt.Errorf("Cannot start post process service with empty template.")
	}

	// Process container.
	serverAddress, err := ex.Container.ProcessContainer(ctx, template)
	if err != nil {
		return nil, errors.Annotate(err, "error processing container: ").Err()
	}

	ex.ServerAddress = serverAddress

	// Connect with the service.
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(
			ctx,
			"error during connecting server at %s: %s",
			serverAddress,
			err.Error())
		return nil, err
	}
	logging.Infof(ctx, "Connected with service.")

	// Create new client.
	postProcessClient := api.NewPostTestServiceClient(conn)
	if postProcessClient == nil {
		return nil, fmt.Errorf("PostTestServiceClient is nil")
	}

	return postProcessClient, nil
}

// postProcessRunActivitiesCommandExecution executes the post process run activities command.
func (ex *PostProcessExecutor) postProcessRunActivitiesCommandExecution(
	ctx context.Context,
	cmd *commands.PostProcessRunActivitiesCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "Post process install")
	defer func() { step.End(err) }()

	reqs := &testapi.RunActivitiesRequest{
		Requests: []*testapi.Request{
			{
				Request: &testapi.Request_GetFwInfoRequest{},
			},
			{
				Request: &testapi.Request_GetGfxInfoRequest{},
			},
		},
	}
	common.WriteProtoToStepLog(ctx, step, reqs, "post process requests")

	logsLoc, err := ex.Container.GetLogsLocation()
	if err != nil {
		logging.Infof(ctx, "error during getting container log location: %s", err)
		return err
	}
	containerLog := step.Log("Post-process Log")

	taskDone, wg, err := common.StreamLogAsync(ctx, logsLoc, containerLog)
	if err != nil {
		logging.Infof(ctx, "Warning: error during reading container log: %s", err)
	}

	resps := &testapi.RunActivitiesResponse{
		Responses: make([]*testapi.RunActivityResponse, 0, len(reqs.GetRequests())),
	}
	for _, req := range reqs.Requests {
		resp, err := ex.PostProcessServiceClient.RunActivity(ctx, &testapi.RunActivityRequest{Request: req})
		if err != nil {
			err = errors.Annotate(err, "Post process run activities cmd err: ").Err()
			return err
		}
		resps.Responses = append(resps.Responses, resp)
	}
	if taskDone != nil {
		taskDone <- true // Notify logging process that main task is done
	}
	wg.Wait() // Wait for the logging to complete

	respsCount := len(resps.GetResponses())
	step.SetSummaryMarkdown(fmt.Sprintf("post process response count: %d", respsCount))
	step.AddTagValue("post_process_response_count", strconv.Itoa(respsCount))
	cmd.RunActivitiesResponse = resps
	common.WriteProtoToStepLog(ctx, step, resps, "post process responses")

	return err
}
