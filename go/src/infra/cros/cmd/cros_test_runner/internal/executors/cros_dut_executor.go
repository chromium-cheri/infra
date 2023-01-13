package executors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	test_api "go.chromium.org/chromiumos/config/go/test/api"
	lab_api "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/cros_test_runner/common"
	"infra/cros/cmd/cros_test_runner/internal/commands"
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// CrosDutExecutor represents executor for all cros-dut related commands.
type CrosDutExecutor struct {
	*interfaces.AbstractExecutor

	NamePrefix           string
	Container            interfaces.ContainerInterface
	CrosDutServiceClient test_api.DutServiceClient
	DutServerAddress     *lab_api.IpEndpoint
	ServerAddress        string
}

func NewCrosDutExecutor(container interfaces.ContainerInterface) interfaces.ExecutorInterface {
	return &CrosDutExecutor{AbstractExecutor: interfaces.NewAbstractExecutor(CrosDutExecutorType), Container: container}
}

func (ex *CrosDutExecutor) ExecuteCommand(ctx context.Context, cmdInterface interfaces.CommandInterface) error {
	switch cmd := cmdInterface.(type) {
	case *commands.DutServiceStartCmd:
		return ex.dutStartCommandExecution(ctx, cmd)
	default:
		return fmt.Errorf("Command type %s is not supported by %s executor type!", cmd.GetCommandType(), ex.GetExecutorType())
	}
}

// dutStartCommandExecution executes the dut start command.
func (ex *CrosDutExecutor) dutStartCommandExecution(ctx context.Context, cmd *commands.DutServiceStartCmd) error {
	var err error
	step, ctx := build.StartStep(ctx, "Dut service start")
	defer func() { step.End(err) }()

	err = ex.Start(ctx, cmd.CacheServerAddress, cmd.DutSshAddress)
	if err != nil {
		errors.Annotate(err, "Start provision cmd err: ")
	}

	cmd.DutServerAddress = ex.DutServerAddress

	return err
}

// Start starts the cros-dut server.
func (ex *CrosDutExecutor) Start(ctx context.Context, cacheServerAddress *lab_api.IpEndpoint, dutSshAddress *lab_api.IpEndpoint) error {
	dutTemplate := &test_api.CrosDutTemplate{CacheServer: cacheServerAddress, DutAddress: dutSshAddress}
	template := &api.Template{Container: &api.Template_CrosDut{CrosDut: dutTemplate}}

	// Process container.
	serverAddress, err := ex.Container.ProcessContainer(ctx, template)
	if err != nil {
		return errors.Annotate(err, "error processing container: ").Err()
	}
	ex.ServerAddress = serverAddress

	// Connect with the service.
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		logging.Infof(ctx, "error during connecting with dut server at %s: %s", serverAddress, err.Error())
		return err
	}
	logging.Infof(ctx, "Connected with dut service.")

	// Process dut server address.
	addressInfo := strings.Split(serverAddress, ":")
	if len(addressInfo) != 2 {
		return fmt.Errorf("invalid dut server address!")
	}
	port, err := strconv.Atoi(addressInfo[1])
	if err != nil {
		return fmt.Errorf("error during extracting port info: %s", err)
	}
	ex.DutServerAddress = &lab_api.IpEndpoint{Address: addressInfo[0], Port: int32(port)}

	// Create new client.
	dutClient := api.NewDutServiceClient(conn)
	if dutClient == nil {
		return fmt.Errorf("DutServiceClient is nil")
	}

	ex.CrosDutServiceClient = dutClient

	return nil
}
