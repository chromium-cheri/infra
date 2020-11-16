package dut

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufspb "infra/unifiedfleet/api/v1/models"
	lab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

const (
	// SwarmingAPIBasePathFormat is the endpoint format for swarming servers.
	SwarmingAPIBasePathFormat = "%s_ah/api/swarming/v1/"
)

// Regexp to enforce the input format
var servoHostPortRegexp = regexp.MustCompile(`^[a-zA-Z0-9\-\.]+:[0-9]+$`)
var deployDimensionRegexp = regexp.MustCompile(`^[a-zA-Z1-9\-\.\_]+:[a-zA-Z0-9\-\.\_\$\{\}]+$`)
var defaultDeployTaskActions = []string{"stage-usb", "install-test-image", "update-label", "install-firmware", "verify-recovery-mode", "run-pre-deploy-verification"}

// AddDUTCmd adds a MachineLSE to the database. And starts a swarming job to deploy.
var AddDUTCmd = &subcommands.Command{
	UsageLine: "dut [options ...]",
	ShortDesc: "Deploy a dut",
	LongDesc:  cmdhelp.AddDUTLongDesc,
	CommandRun: func() subcommands.CommandRun {
		c := &addDUT{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.hostname, "name", "", "hostname of the DUT")
		c.Flags.StringVar(&c.machine, "machine", "", "asset tag of the machine")
		c.Flags.StringVar(&c.servo, "servo", "", "servo hostname and port as hostname:port")
		c.Flags.StringVar(&c.pool, "pool", "", "pool assigned to the DUT")
		c.Flags.StringVar(&c.newSpecsFile, "f", "", cmdhelp.DUTRegistrationFileText)
		c.Flags.BoolVar(&c.deploy, "deploy", true, "run the deploy task")
		c.Flags.Int64Var(&c.deployTaskTimeout, "deploy-timeout", utils.DeployTaskExecutionTimeout, "execution timeout for deploy task in seconds")
		c.Flags.BoolVar(&c.ufs, "ufs", true, "update UFS with the DUT info")
		c.Flags.Var(flag.StringSlice(&c.deployActions), "deploy-actions", "comma seperated actions for deployment task (default: "+strings.Join(defaultDeployTaskActions, ", ")+")")
		c.Flags.Var(flag.StringSlice(&c.deployDimensions), "deploy-dims", "comma seperated dimensions for deployment (Ex: id:crossk-chromeos1-row4-rack8-host2). 'dut_id:<machine>' and 'pool:<pool>'  dimsensions included by default.")
		return c
	},
}

type addDUT struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	newSpecsFile string
	hostname     string
	machine      string
	servo        string
	pool         string
	rpm          string

	deploy            bool
	ufs               bool
	deployTaskTimeout int64
	deployActions     []string
	deployDimensions  []string
}

func (c *addDUT) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *addDUT) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace()
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)

	// Need authenticator to get user email.
	authenticator, err := cmdlib.NewAuthenticator(ctx, &c.authFlags)
	if err != nil {
		return err
	}

	hc, err := authenticator.Client()
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		if c.ufs {
			fmt.Printf("Using UFS service %s \n", e.UnifiedFleetService)
		}
		if c.deploy {
			fmt.Printf("Using swarming service %s \n", e.SwarmingService)
		}
	}

	// Update the inventory database if enabled
	if c.ufs {
		ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
			C:       hc,
			Host:    e.UnifiedFleetService,
			Options: site.DefaultPRPCOptions,
		})

		machineLSE, err := c.parseArgs()
		if err != nil {
			return err
		}

		var machineLSERequest ufsAPI.CreateMachineLSERequest

		machineLSERequest.MachineLSEId = c.hostname
		machineLSERequest.MachineLSE = machineLSE

		prefix, err := ufsUtil.GetResourcePrefix(machineLSERequest.MachineLSE)
		if err != nil {
			return err
		}
		machineLSERequest.MachineLSE.Name = ufsUtil.AddPrefix(prefix, machineLSERequest.MachineLSE.Name)
		res, err := ic.CreateMachineLSE(ctx, &machineLSERequest)
		if err != nil {
			return err
		}
		res.Name = ufsUtil.RemovePrefix(res.Name)
		utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
		fmt.Printf("Successfully added DUT to UFS: %s \n", res.GetName())
	}

	// Start a swarming deploy task for the DUT.
	if c.deploy {
		service, err := swarming.New(hc)
		if err != nil {
			return err
		}

		// Add base path for swarming API
		service.BasePath = fmt.Sprintf(SwarmingAPIBasePathFormat, e.SwarmingService)
		attemptID := uuid.New().String()

		user, err := authenticator.GetEmail()
		if err != nil {
			return err
		}
		req := utils.DeployDutTask(e, c.deployTaskTimeout, user, attemptID, c.machine, c.pool, c.deployActions, c.deployDimensions)

		resp, err := service.Tasks.New(req).Context(ctx).Do()
		if err != nil {
			return err
		}
		fmt.Printf("Triggered Deploy task for DUT %s. Follow the deploy job at %stask?id=%s", c.hostname, e.SwarmingService, resp.TaskId)
	}
	return nil
}

func (c addDUT) validateArgs() error {
	if !c.deploy && !c.ufs {
		return cmdlib.NewQuietUsageError(c.Flags, "Nothing to do. Choose deploy=true and/or ufs=true")
	}
	if c.ufs && c.newSpecsFile == "" {
		if c.hostname == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Need hostname to create a DUT")
		}
		if c.machine == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Need machine ID to create a DUT")
		}
		if c.servo == "" || !servoHostPortRegexp.MatchString(c.servo) {
			return cmdlib.NewQuietUsageError(c.Flags, "Bad or missing servo config to create a DUT")
		}
	}
	if c.deploy {
		if c.pool == "" {
			return cmdlib.NewQuietUsageError(c.Flags, "Need swarming pool to create a DUT")
		}
		if len(c.deployDimensions) != 0 {
			for _, dim := range c.deployDimensions {
				if !deployDimensionRegexp.MatchString(dim) {
					return cmdlib.NewQuietUsageError(c.Flags, "Invalid deploy dimension")
				}
			}
		}
	}
	return nil
}

func (c *addDUT) parseArgs() (*ufspb.MachineLSE, error) {
	machineLSE := &ufspb.MachineLSE{}
	if c.newSpecsFile != "" {
		if err := utils.ParseJSONFile(c.newSpecsFile, machineLSE); err != nil {
			return nil, err
		}
		return machineLSE, nil
	}

	machineLSE.Hostname = c.hostname
	machineLSE.Machines = []string{c.machine}

	servoHostnamePort := strings.Split(c.servo, ":")
	if len(servoHostnamePort) != 2 {
		return nil, cmdlib.NewQuietUsageError(c.Flags, "Invalid servo configuration")
	}
	port, err := strconv.ParseInt(servoHostnamePort[1], 10, 32)
	if err != nil {
		return nil, err
	}

	machineLSE.Lse = &ufspb.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
			ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
				DeviceLse: &ufspb.ChromeOSDeviceLSE{
					Device: &ufspb.ChromeOSDeviceLSE_Dut{
						Dut: &lab.DeviceUnderTest{
							Hostname: c.hostname,
							Peripherals: &lab.Peripherals{
								Servo: &lab.Servo{
									ServoHostname: servoHostnamePort[0],
									ServoPort:     int32(port),
								},
							},
							Pools: []string{c.pool},
						},
					},
				},
			},
		},
	}
	return machineLSE, nil
}
