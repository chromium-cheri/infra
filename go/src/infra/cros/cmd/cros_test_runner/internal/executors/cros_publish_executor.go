package executors

import (
	"context"
	"fmt"

	_go "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"
	test_api "go.chromium.org/chromiumos/config/go/test/api"
	test_api_metadata "go.chromium.org/chromiumos/config/go/test/api/metadata"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/anypb"

	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/commands"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// CrosPublishExecutor represents executor for all cros-publish related commands.
type CrosPublishExecutor struct {
	*interfaces.AbstractExecutor

	Container               interfaces.ContainerInterface
	GcsPublishServiceClient test_api.GenericPublishServiceClient
	TkoPublishServiceClient test_api.GenericPublishServiceClient
	RdbPublishServiceClient test_api.GenericPublishServiceClient
	ServerAddress           string
}

func NewCrosPublishExecutor(container interfaces.ContainerInterface, execType interfaces.ExecutorType) interfaces.ExecutorInterface {
	if execType != CrosGcsPublishExecutorType && execType != CrosTkoPublishExecutorType && execType != CrosRdbPublishExecutorType {
		return nil
	}
	return &CrosPublishExecutor{AbstractExecutor: interfaces.NewAbstractExecutor(execType), Container: container}
}

func (ex *CrosPublishExecutor) ExecuteCommand(ctx context.Context, cmdInterface interfaces.CommandInterface) error {
	switch cmd := cmdInterface.(type) {
	case *commands.GcsPublishServiceStartCmd:
		return ex.gcsPublishStartCommandExecution(ctx, cmd)
	case *commands.GcsPublishUploadCmd:
		return ex.gcsPublishUploadCommandExecution(ctx, cmd)
	case *commands.RdbPublishServiceStartCmd:
		return ex.rdbPublishStartCommandExecution(ctx, cmd)
	case *commands.RdbPublishUploadCmd:
		return ex.rdbPublishUploadCommandExecution(ctx, cmd)
	case *commands.TkoPublishServiceStartCmd:
		return ex.tkoPublishStartCommandExecution(ctx, cmd)
	case *commands.TkoPublishUploadCmd:
		return ex.tkoPublishUploadCommandExecution(ctx, cmd)
	default:
		return fmt.Errorf("Command type %s is not supported by %s executor type!", cmd.GetCommandType(), ex.GetExecutorType())
	}
}

// -- GCS Commands --

// gcsPublishStartCommandExecution executes the gcs-publish start command.
func (ex *CrosPublishExecutor) gcsPublishStartCommandExecution(ctx context.Context, cmd *commands.GcsPublishServiceStartCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "gcs-publish service start")
	defer func() { step.End(err) }()

	gcsPublishTemplate := &test_api.CrosPublishTemplate{PublishType: test_api.CrosPublishTemplate_PUBLISH_GCS, PublishSrcDir: cmd.GcsPublishSrcDir}
	publishClient, err := ex.Start(ctx, &api.Template{Container: &api.Template_CrosPublish{CrosPublish: gcsPublishTemplate}}, step)
	if err != nil {
		return errors.Annotate(err, "Start gcs-publish cmd err: ").Err()
	}

	ex.GcsPublishServiceClient = publishClient

	return err
}

// gcsPublishUploadCommandExecution executes the gcs-publish upload command.
func (ex *CrosPublishExecutor) gcsPublishUploadCommandExecution(ctx context.Context, cmd *commands.GcsPublishUploadCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "gcs-publish upload")
	defer func() { step.End(err) }()
	step.SetSummaryMarkdown(fmt.Sprintf("* [GCS Link](%s)", getGcsClickableLink(cmd.GcsUrl)))

	// Create request.
	artifactDirPath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: common.GcsPublishTestArtifactsDir}
	gcsPath := &_go.StoragePath{HostType: _go.StoragePath_GS, Path: cmd.GcsUrl}
	gcsMetadata, err := anypb.New(&test_api.PublishGcsMetadata{GcsPath: gcsPath})
	if err != nil {
		return errors.Annotate(err, "Creating publish gcs metadata err: ").Err()
	}

	gcsPublishReq := &test_api.PublishRequest{ArtifactDirPath: artifactDirPath, TestResponse: nil, Metadata: gcsMetadata}
	common.WriteProtoToStepLog(ctx, step, gcsPublishReq, "gcs publish request")

	// Get container logs location.
	logsLoc, err := ex.Container.GetLogsLocation()
	if err != nil {
		logging.Infof(ctx, "error during getting container log location: %s", err)
		return err
	}

	// Stream logs async to build step.
	containerLog := step.Log("Cros-gcs-publish Log")
	taskDone, wg, err := common.StreamLogAsync(ctx, logsLoc, containerLog)
	if err != nil {
		logging.Infof(ctx, "Warning: error during reading container log: %s", err)
	}

	// Publish.
	resp, err := ex.Publish(ctx, gcsPublishReq, ex.GcsPublishServiceClient, step)
	taskDone <- true // Notify logging process that main task is done
	wg.Wait()        // wait for the logging to complete

	if err != nil {
		return errors.Annotate(err, "gcs-publish publish cmd err: ").Err()
	}

	common.WriteProtoToStepLog(ctx, step, resp, "gcs-publish response")

	return err
}

// -- RDB Commands --
// rdbPublishStartCommandExecution executes the rdb-publish start command.
func (ex *CrosPublishExecutor) rdbPublishStartCommandExecution(ctx context.Context, cmd *commands.RdbPublishServiceStartCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "rdb-publish service start")
	defer func() { step.End(err) }()

	rdbPublishTemplate := &test_api.CrosPublishTemplate{PublishType: test_api.CrosPublishTemplate_PUBLISH_RDB}
	publishClient, err := ex.Start(ctx, &api.Template{Container: &api.Template_CrosPublish{CrosPublish: rdbPublishTemplate}}, step)
	if err != nil {
		return errors.Annotate(err, "Start rdb-publish cmd err: ").Err()
	}

	ex.RdbPublishServiceClient = publishClient

	return err
}

// rdbPublishUploadCommandExecution executes the rdb-publish upload command.
func (ex *CrosPublishExecutor) rdbPublishUploadCommandExecution(ctx context.Context, cmd *commands.RdbPublishUploadCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "rdb-publish upload")
	defer func() { step.End(err) }()
	step.SetSummaryMarkdown(fmt.Sprintf("* [Stainless Link](%s)", cmd.StainlessUrl))

	// Create request.
	rdbMetadata, err := anypb.New(&test_api_metadata.PublishRdbMetadata{CurrentInvocationId: cmd.CurrentInvocationId, TestResult: cmd.TestResultForRdb, StainlessUrl: cmd.StainlessUrl})
	if err != nil {
		return errors.Annotate(err, "Creating publish rdb metadata err: ").Err()
	}

	// TODO (azrhaman): remove artifactDirPath after unnecessary rdb validation is removed.
	artifactDirPath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: "/tmp/rdb-publish-test-artifacts/"}
	rdbPublishReq := &test_api.PublishRequest{ArtifactDirPath: artifactDirPath, TestResponse: nil, Metadata: rdbMetadata}
	common.WriteProtoToStepLog(ctx, step, rdbPublishReq, "rdb publish request")

	// Get container logs location.
	logsLoc, err := ex.Container.GetLogsLocation()
	if err != nil {
		logging.Infof(ctx, "error during getting container log location: %s", err)
		return err
	}

	// Stream logs async to build step.
	containerLog := step.Log("cros-gcs-publish Log")
	taskDone, wg, err := common.StreamLogAsync(ctx, logsLoc, containerLog)
	if err != nil {
		logging.Infof(ctx, "Warning: error during reading container log: %s", err)
	}

	// Publish.
	resp, err := ex.Publish(ctx, rdbPublishReq, ex.RdbPublishServiceClient, step)
	taskDone <- true // Notify logging process that main task is done
	wg.Wait()        // Wait for the logging to complete

	if err != nil {
		return errors.Annotate(err, "rdb-publish publish cmd err: ").Err()
	}

	common.WriteProtoToStepLog(ctx, step, resp, "rdb-publish response")

	return err
}

// -- TKO Commands --

// tkoPublishStartCommandExecution executes the tko-publish start command.
func (ex *CrosPublishExecutor) tkoPublishStartCommandExecution(ctx context.Context, cmd *commands.TkoPublishServiceStartCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "tko-publish service start")
	defer func() { step.End(err) }()

	tkoPublishTemplate := &test_api.CrosPublishTemplate{PublishType: test_api.CrosPublishTemplate_PUBLISH_TKO, PublishSrcDir: cmd.TkoPublishSrcDir}
	publishClient, err := ex.Start(ctx, &api.Template{Container: &api.Template_CrosPublish{CrosPublish: tkoPublishTemplate}}, step)
	if err != nil {
		return errors.Annotate(err, "Start tko-publish cmd err: ").Err()
	}

	ex.TkoPublishServiceClient = publishClient

	return err
}

// tkoPublishUploadCommandExecution executes the tko-publish upload command.
func (ex *CrosPublishExecutor) tkoPublishUploadCommandExecution(ctx context.Context, cmd *commands.TkoPublishUploadCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "tko-publish upload")
	defer func() { step.End(err) }()

	// Create request.
	artifactDirPath := &_go.StoragePath{HostType: _go.StoragePath_LOCAL, Path: common.TKOPublishTestArtifactsDir}
	tkoMetadata, err := anypb.New(&test_api.PublishTkoMetadata{JobName: cmd.TkoJobName})
	if err != nil {
		return errors.Annotate(err, "Creating publish tko metadata err: ").Err()
	}

	tkoPublishReq := &test_api.PublishRequest{ArtifactDirPath: artifactDirPath, TestResponse: nil, Metadata: tkoMetadata}
	common.WriteProtoToStepLog(ctx, step, tkoPublishReq, "tko publish request")

	// Get container logs location.
	logsLoc, err := ex.Container.GetLogsLocation()
	if err != nil {
		logging.Infof(ctx, "error during getting container log location: %s", err)
		return err
	}

	// Stream logs async to build step.
	containerLog := step.Log("cros-tko-publish Log")
	taskDone, wg, err := common.StreamLogAsync(ctx, logsLoc, containerLog)
	if err != nil {
		logging.Infof(ctx, "Warning: error during reading container log: %s", err)
	}

	// Publish.
	resp, err := ex.Publish(ctx, tkoPublishReq, ex.TkoPublishServiceClient, step)
	taskDone <- true // Notify logging process that main task is done
	wg.Wait()        // wait for the logging to complete

	if err != nil {
		return errors.Annotate(err, "tko-publish publish cmd err: ").Err()
	}

	common.WriteProtoToStepLog(ctx, step, resp, "tko-publish response")

	return err
}

// Start starts the cros-publish server.
func (ex *CrosPublishExecutor) Start(ctx context.Context, template *api.Template, step *build.Step) (test_api.GenericPublishServiceClient, error) {
	// Process container.
	serverAddress, err := ex.Container.ProcessContainer(ctx, template)
	if err != nil {
		return nil, errors.Annotate(err, "error processing container: ").Err()
	}

	ex.ServerAddress = serverAddress

	// Connect with the service.
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(ctx, "error during connecting server at %s: %s", serverAddress, err.Error())
		return nil, err
	}
	logging.Infof(ctx, "Connected with service.")

	// Create new client.
	publishClient := api.NewGenericPublishServiceClient(conn)
	if publishClient == nil {
		return nil, fmt.Errorf("GenericPublishServiceClient is nil")
	}

	return publishClient, nil
}

// Publish invokes the publish endpoint of cros-publish.
func (ex *CrosPublishExecutor) Publish(ctx context.Context, publishReq *test_api.PublishRequest, publishClient test_api.GenericPublishServiceClient, step *build.Step) (*test_api.PublishResponse, error) {
	if publishClient == nil {
		return nil, fmt.Errorf("CrosPublishServiceClient is nil in CrosPublishExecutor")
	}
	publishOp, err := publishClient.Publish(ctx, publishReq, grpc.EmptyCallOption{})
	if err != nil {
		return nil, errors.Annotate(err, "publish failure: ").Err()
	}

	opResp, err := common.ProcessLro(ctx, publishOp)
	if err != nil {
		return nil, errors.Annotate(err, "publish lro failure: ").Err()
	}

	publishResp := &test_api.PublishResponse{}
	if err := opResp.UnmarshalTo(publishResp); err != nil {
		logging.Infof(ctx, "publish lro response unmarshalling failed: %s", err.Error())
		return nil, errors.Annotate(err, "publish lro response unmarshalling failed: ").Err()
	}

	return publishResp, nil
}

func getGcsClickableLink(gsUrl string) string {
	return fmt.Sprintf("%s%s", common.GcsUrlPrefix, gsUrl[len("gs://"):])
}
