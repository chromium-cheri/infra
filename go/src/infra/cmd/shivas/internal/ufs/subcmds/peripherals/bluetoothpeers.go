package peripherals

import (
	"fmt"
	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	lab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	rpc "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/util"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/grpc/prpc"
)

const errPrefix = "shiavas/peripherals"

// BluetoothPeersCmd supports adding, removing, or completely replacing Bluetooth peers on a DUT.
var BluetoothPeersCmd = &subcommands.Command{
	UsageLine: "btp [Options...]",
	ShortDesc: "Manage Bluetooth peers connect to a DUT",
	LongDesc:  cmdhelp.ManageBTPsLongDesc,
	CommandRun: func() subcommands.CommandRun {
		var c manageBTPsCmd
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.dutName, "dut", "", "DUT name to update")
		c.Flags.Var(flag.StringSlice(&c.hostnames), "hostname", "hostname for Bluetooth peer, can be specified multiple times")

		c.Flags.BoolVar(&c.add, "add", false, "adds specified Bluetooth peers to the DUT")
		c.Flags.BoolVar(&c.replace, "replace", false, "replaces the Bluetooth peers attached to the DUT with specified list")
		c.Flags.BoolVar(&c.delete, "delete", false, "deletes specified Bluetooth peers from DUT")
		return &c
	},
}

// manageBTPsCmd supports adding, replacing, or deleting BTPs.
type manageBTPsCmd struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	dutName   string
	hostnames []string
	hostsMap  map[string]bool // set of hostnames

	// Actions
	add     bool
	replace bool
	delete  bool
}

// Run executed the BTP management subcommand. It cleans up passed flags and validates them.
func (c *manageBTPsCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.run(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// run implements the core logic for Run.
func (c *manageBTPsCmd) run(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.cleanAndValidateFlags(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, util.OSNamespace)

	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UFS service %s\n", e.UnifiedFleetService)
	}

	client := rpc.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})

	machine, err := client.GetMachineLSE(ctx, &rpc.GetMachineLSERequest{
		Name: util.AddPrefix(util.MachineLSECollection, c.dutName),
	})
	if err != nil {
		return err
	}
	if err := utils.IsDUT(machine); err != nil {
		return fmt.Errorf("%s: DUT name is not a chromeOS machine", errPrefix)
	}

	var (
		peripherals = machine.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
		currentBTPs = peripherals.GetBluetoothPeers()
	)

	nb, err := c.newBTPs(currentBTPs)
	if err != nil {
		return err
	}

	peripherals.BluetoothPeers = nb
	// Currently field masks are implemented in a limited way. Subsequent update on UFS could
	// add field masks for BTPs and then they could be included here. Related b/226024082.
	_, err = client.UpdateMachineLSE(ctx, &rpc.UpdateMachineLSERequest{MachineLSE: machine})
	return err
}

// newBTPs returns a new list of BTPs based on the action specified in c and current list.
func (c *manageBTPsCmd) newBTPs(current []*lab.BluetoothPeer) ([]*lab.BluetoothPeer, error) {
	if c.add {
		return c.addBTPs(current)
	}
	if c.delete {
		return c.deleteBTPs(current)
	}
	if c.replace {
		return c.passedBTPs(), nil
	}
	return nil, fmt.Errorf("%s: should never get here because all actions should be covered", errPrefix)
}

// passedBTPs returns a list of BTPs passed on the CLI.
func (c *manageBTPsCmd) passedBTPs() []*lab.BluetoothPeer {
	var ret []*lab.BluetoothPeer
	for _, h := range c.hostnames {
		ret = append(ret, createBTP(h))
	}
	return ret
}

// addBTPs takes the current list of BTPs and returns a new list with BTPs specified in c added.
// It returns an error if a duplicate is specified.
func (c *manageBTPsCmd) addBTPs(current []*lab.BluetoothPeer) ([]*lab.BluetoothPeer, error) {
	var ret []*lab.BluetoothPeer
	for _, btp := range current {
		h := btp.GetRaspberryPi().GetHostname()
		if c.hostsMap[h] {
			return nil, fmt.Errorf("%s: BTP host %s already exists", errPrefix, h)
		}
		ret = append(ret, btp)
	}
	ret = append(ret, c.passedBTPs()...)
	return ret, nil
}

// deleteBTPs takes the current list of BTPs and returns a new list with BTPs specified in c removed.
// It returns an error if a non-existent BTP is attempted to be removed.
func (c *manageBTPsCmd) deleteBTPs(current []*lab.BluetoothPeer) ([]*lab.BluetoothPeer, error) {
	currentMap := make(map[string]*lab.BluetoothPeer)
	for _, btp := range current {
		currentMap[btp.GetRaspberryPi().GetHostname()] = btp
	}

	for _, h := range c.hostnames {
		if _, ok := currentMap[h]; !ok {
			return nil, fmt.Errorf("%s: BTP host %s does not exist", errPrefix, h)
		}
		delete(currentMap, h)
	}

	var ret []*lab.BluetoothPeer
	for _, btp := range currentMap {
		ret = append(ret, btp)
	}
	return ret, nil
}

const (
	errDUTMissing        = "'-dut' is required"
	errNoHostname        = "at least one '-hostname' is required"
	errNeedOnlyOneAction = "exactly one of '-add', '-replace', '-delete' needs to be specified"
)

// cleanAndValidateFlags returns an error with the result of all validations. It also cleans up
// empty and duplicate hostnames.
func (c *manageBTPsCmd) cleanAndValidateFlags() error {
	errStrs := []string{"Wrong usage!!"}
	if len(c.dutName) == 0 {
		errStrs = append(errStrs, errDUTMissing)
	}

	if c.hostsMap == nil {
		c.hostsMap = map[string]bool{}
	}
	var hostnames []string
	for _, h := range c.hostnames {
		// Empty hostname
		if len(h) == 0 {
			if c.commonFlags.Verbose() {
				fmt.Println("Empty hostname specified")
			}
			continue
		}

		// Duplicate hostname
		if c.hostsMap[h] {
			if c.commonFlags.Verbose() {
				fmt.Println("Duplicate hostname specified:", h)
			}
			continue
		}
		c.hostsMap[h] = true
		hostnames = append(hostnames, h)
	}
	c.hostnames = hostnames
	if len(c.hostnames) == 0 {
		errStrs = append(errStrs, errNoHostname)
	}

	var actionN int
	if c.add {
		actionN++
	}
	if c.replace {
		actionN++
	}
	if c.delete {
		actionN++
	}
	if actionN != 1 {
		errStrs = append(errStrs, errNeedOnlyOneAction)
	}

	// We start with a header pre-populated in the slice.
	if len(errStrs) == 1 {
		return nil
	}

	return cmdlib.NewQuietUsageError(c.Flags, strings.Join(errStrs, "\n"))
}

// createBTP creates a *lab.BluetoothPeer object with initial working state.
func createBTP(hostname string) *lab.BluetoothPeer {
	return &lab.BluetoothPeer{
		Device: &lab.BluetoothPeer_RaspberryPi{
			RaspberryPi: &lab.RaspberryPi{
				Hostname: hostname,
				State:    lab.PeripheralState_WORKING,
			},
		},
	}
}
