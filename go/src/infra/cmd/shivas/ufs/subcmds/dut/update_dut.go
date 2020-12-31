// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/genproto/protobuf/field_mask"

	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	swarming "infra/libs/swarming"
	ufspb "infra/unifiedfleet/api/v1/models"
	lab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

var defaultRedeployTaskActions = []string{"run-pre-deploy-verification"}
var ufsOp = "Update UFS"       // Summary table column name for update operation.
var swarmingOp = "Deploy task" // Summary table column name for swarming operation.

// UpdateDUTCmd update dut by given hostname.
var UpdateDUTCmd = &subcommands.Command{
	UsageLine: "dut [options]",
	ShortDesc: "Update a DUT.",
	LongDesc:  cmdhelp.UpdateDUTLongDesc,
	CommandRun: func() subcommands.CommandRun {
		c := &updateDUT{
			pools:         []string{},
			deployTags:    shivasTags,
			deployActions: defaultRedeployTaskActions,
		}
		// Initialize servo setup types
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.newSpecsFile, "f", "", cmdhelp.DUTUpdateFileText)

		c.Flags.StringVar(&c.hostname, "name", "", "hostname of the DUT.")
		c.Flags.StringVar(&c.asset, "asset", "", "asset tag of the machine.")
		c.Flags.StringVar(&c.servo, "servo", "", "servo hostname and port as hostname:port. Clearing this field will delete the servo in DUT. "+cmdhelp.ClearFieldHelpText)
		c.Flags.StringVar(&c.servoSerial, "servo-serial", "", "serial number for the servo.")
		c.Flags.StringVar(&c.servoSetupType, "servo-setup", "", "servo setup type. Allowed values are "+cmdhelp.ServoSetupTypeAllowedValuesString()+".")
		c.Flags.Var(utils.CSVString(&c.pools), "pools", "comma seperated pools assigned to the DUT.")
		c.Flags.StringVar(&c.rpm, "rpm", "", "rpm assigned to the DUT. Clearing this field will delete rpm. "+cmdhelp.ClearFieldHelpText)
		c.Flags.StringVar(&c.rpmOutlet, "rpm-outlet", "", "rpm outlet used for the DUT.")
		c.Flags.StringVar(&c.deploymentTicket, "ticket", "", "the deployment ticket for this machine. "+cmdhelp.ClearFieldHelpText)
		c.Flags.Var(utils.CSVString(&c.tags), "tags", "comma separated tags. You can only append new tags or delete all of them. "+cmdhelp.ClearFieldHelpText)
		c.Flags.StringVar(&c.state, "state", "", cmdhelp.StateHelp)
		c.Flags.StringVar(&c.description, "desc", "", "description for the machine. "+cmdhelp.ClearFieldHelpText)
		c.Flags.Int64Var(&c.deployTaskTimeout, "deploy-timeout", swarming.DeployTaskExecutionTimeout, "execution timeout for deploy task in seconds.")
		c.Flags.BoolVar(&c.ignoreUFS, "ignore-ufs", false, "skip updating UFS create a redeploy task.")
		c.Flags.BoolVar(&c.ignoreDeploy, "ignore-deploy", false, "skip redeploy task creation.")
		c.Flags.Var(utils.CSVString(&c.deployTags), "deploy-tags", "comma seperated tags for deployment task.")
		c.Flags.BoolVar(&c.deployDownloadImage, "deploy-download-image", false, "download image and stage usb.")
		c.Flags.BoolVar(&c.deployInstallFirmware, "deploy-install-fw", false, "install firmware.")
		c.Flags.BoolVar(&c.deployInstallOS, "deploy-install-os", false, "install os image.")
		return c
	},
}

type updateDUT struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	newSpecsFile   string
	hostname       string
	asset          string
	servo          string
	servoSerial    string
	servoSetupType string
	pools          []string
	rpm            string
	rpmOutlet      string

	ignoreDeploy          bool
	ignoreUFS             bool
	deployTaskTimeout     int64
	deployActions         []string
	deployTags            []string
	deployDownloadImage   bool
	deployInstallOS       bool
	deployInstallFirmware bool

	deploymentTicket string
	tags             []string
	state            string
	description      string
}

func (c *updateDUT) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *updateDUT) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	// Using a map to collect deploy tasks. This ensures single deploy task per DUT.
	var deployTasks map[string]*ufspb.MachineLSE

	// operations are used to display the results in the end.
	var operations []string

	if err := c.validateArgs(); err != nil {
		return err
	}

	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace()
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}

	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		if !c.ignoreUFS {
			fmt.Printf("Using UFS service %s \n", e.UnifiedFleetService)
		}
		fmt.Printf("Using swarming service %s \n", e.SwarmingService)
	}

	requests, err := c.parseArgs()
	if err != nil {
		return err
	}

	if !c.ignoreDeploy {
		deployTasks = make(map[string]*ufspb.MachineLSE)
		for _, req := range requests {
			deployTasks[req.MachineLSE.GetName()] = req.MachineLSE
		}
	}

	// Initialize table with required columns.
	if !c.ignoreUFS {
		operations = append(operations, ufsOp)
	}
	if !c.ignoreDeploy {
		operations = append(operations, swarmingOp)
	}
	resTable := utils.NewSummaryResultsTable("DUT", operations)

	// Update the UFS database if enabled.
	if !c.ignoreUFS {
		ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
			C:       hc,
			Host:    e.UnifiedFleetService,
			Options: site.DefaultPRPCOptions,
		})
		for _, req := range requests {
			req.MachineLSE.Name = ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, req.MachineLSE.Name)

			err := c.updateDUTToUFS(ctx, ic, req)
			if err != nil {
				fmt.Printf("Unable to update %s: %s\n", req.MachineLSE.GetHostname(), err.Error())
				if !c.ignoreDeploy {
					// Skip deploy task if there was an error updating to UFS.
					delete(deployTasks, req.MachineLSE.GetHostname())
					// Record failure to deploy.
					resTable.RecordResult(swarmingOp, req.MachineLSE.GetHostname(), err)
				}
			}
			// Record update UFS operation.
			resTable.RecordResult("Update UFS", req.MachineLSE.GetHostname(), err)
		}
	}

	// Swarm a deploy task if enabled.
	if !c.ignoreDeploy {
		tc, err := swarming.NewTaskCreator(ctx, &c.authFlags, e.SwarmingService)
		if err != nil {
			return err
		}
		tc.LogdogService = e.LogdogService
		tc.SwarmingServiceAccount = e.SwarmingServiceAccount

		for _, lse := range deployTasks {
			lse.Name = ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, lse.Name)
			err := c.deployDUTToSwarming(ctx, tc, lse)
			if err != nil {
				fmt.Printf("Unable to deploy task for %s: %s\n", lse.GetHostname(), err.Error())
			}
			// Record swarming operation result.
			resTable.RecordResult(swarmingOp, lse.GetHostname(), err)
		}
		// Display URL for all tasks if there are more than one.
		if len(deployTasks) > 1 {
			fmt.Printf("\nTriggered deployment task(s). Follow at: %s\n\n", tc.SessionTasksURL())
		}
	}

	fmt.Println("\nSummary of operations:")
	resTable.PrintResultsTable(os.Stdout, true)

	return nil
}

func (c updateDUT) validateArgs() error {
	if c.ignoreUFS && c.ignoreDeploy {
		return cmdlib.NewQuietUsageError(c.Flags, "Nothing to do. disable ignore-ufs or ignore-delpoy")
	}
	if c.newSpecsFile == "" && c.hostname == "" {
		return cmdlib.NewQuietUsageError(c.Flags, "Need hostname to create a DUT")
	}
	if !c.ignoreUFS && c.newSpecsFile == "" {
		if _, ok := lab.ServoSetupType_value[appendServoSetupPrefix(c.servoSetupType)]; c.servoSetupType != "" && !ok {
			return cmdlib.NewQuietUsageError(c.Flags, "Invalid servo setup. Valid values are "+cmdhelp.ServoSetupTypeAllowedValuesString())
		}
		if c.servo != "" && c.servo != utils.ClearFieldValue {
			_, _, err := parseServoHostnamePort(c.servo)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// parseArgs reads input from the cmd line parameters and generates update dut request.
func (c *updateDUT) parseArgs() ([]*ufsAPI.UpdateMachineLSERequest, error) {
	if c.newSpecsFile != "" {
		if utils.IsCSVFile(c.newSpecsFile) {
			return c.parseMCSV()
		}
		machineLse := &ufspb.MachineLSE{}
		if err := utils.ParseJSONFile(c.newSpecsFile, machineLse); err != nil {
			return nil, err
		}
		// json input updates without a mask.
		return []*ufsAPI.UpdateMachineLSERequest{{
			MachineLSE: machineLse,
		}}, nil
	}

	lse, mask, err := c.initializeLSEAndMask(nil)
	if err != nil {
		return nil, err
	}
	// Update delpoy actions list.
	c.updateDeployActions()
	return []*ufsAPI.UpdateMachineLSERequest{{
		MachineLSE: lse,
		UpdateMask: mask,
	}}, nil
}

// parseMCSV generates update request from mcsv file.
func (c *updateDUT) parseMCSV() ([]*ufsAPI.UpdateMachineLSERequest, error) {
	records, err := utils.ParseMCSVFile(c.newSpecsFile)
	if err != nil {
		return nil, err
	}
	var requests []*ufsAPI.UpdateMachineLSERequest
	for i, rec := range records {
		if i == 0 && utils.LooksLikeHeader(rec) {
			if err := utils.ValidateSameStringArray(mcsvFields, rec); err != nil {
				return nil, err
			}
			continue
		}
		recMap := make(map[string]string)
		for j, title := range mcsvFields {
			recMap[title] = rec[j]
		}
		lse, mask, err := c.initializeLSEAndMask(recMap)
		if err != nil {
			// Print the error and the line number and continue to next one.
			fmt.Printf("Error [%s:%v]: %s\n", c.newSpecsFile, i+1, err.Error())
			continue
		}
		requests = append(requests, &ufsAPI.UpdateMachineLSERequest{
			MachineLSE: lse,
			UpdateMask: mask,
		})
	}
	return requests, nil
}

// initializeLSEAndMask reads inputs from cmd line inputs and generates LSE and corresponding mask.
func (c *updateDUT) initializeLSEAndMask(recMap map[string]string) (*ufspb.MachineLSE, *field_mask.FieldMask, error) {
	var name, servo, servoSerial, servoSetup, rpmHost, rpmOutlet string
	var pools, assets []string
	if recMap != nil {
		// CSV map
		name = recMap["name"]
		// Generate cmdline servo input. This allows for easier validation and assignment.
		if recMap["servo_host"] != "" || recMap["servo_port"] != "" {
			servo = fmt.Sprintf("%s:%s", recMap["servo_host"], recMap["servo_port"])
		}
		servoSerial = recMap["servo_serial"]
		if recMap["servo_setup"] != "" {
			servoSetup = appendServoSetupPrefix(recMap["servo_setup"])
		}
		rpmHost = recMap["rpm_host"]
		rpmOutlet = recMap["rpm_outlet"]
		assets = []string{recMap["asset"]}
		pools = strings.Fields(recMap["pools"])
	} else {
		// command line parameters
		name = c.hostname
		servo = c.servo
		servoSerial = c.servoSerial
		if c.servoSetupType != "" {
			servoSetup = appendServoSetupPrefix(c.servoSetupType)
		}
		rpmHost = c.rpm
		rpmOutlet = c.rpmOutlet
		assets = []string{c.asset}
		pools = c.pools
	}

	// Generate lse and mask
	lse := &ufspb.MachineLSE{
		Lse: &ufspb.MachineLSE_ChromeosMachineLse{
			ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
				ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
					DeviceLse: &ufspb.ChromeOSDeviceLSE{
						Device: &ufspb.ChromeOSDeviceLSE_Dut{
							Dut: &lab.DeviceUnderTest{
								Peripherals: &lab.Peripherals{
									Servo: &lab.Servo{},
									Rpm:   &lab.RPM{},
								},
							},
						},
					},
				},
			},
		},
	}
	mask := &field_mask.FieldMask{}
	lse.Name = name
	lse.Hostname = name
	lse.GetChromeosMachineLse().GetDeviceLse().GetDut().Hostname = name

	// Check and update pools if required.
	if len(pools) > 0 && pools[0] != "" {
		mask.Paths = append(mask.Paths, "dut.pools")
		lse.GetChromeosMachineLse().GetDeviceLse().GetDut().Pools = pools
	}
	// Check if machines are being updated.
	if len(assets) > 0 && assets[0] != "" {
		lse.Machines = assets
		mask.Paths = append(mask.Paths, "machines")
	}

	// Check if description field is being updated/cleared.
	if c.description != "" {
		mask.Paths = append(mask.Paths, "description")
		if c.description != utils.ClearFieldValue {
			lse.Description = c.description
		} else {
			lse.Description = ""
		}
	}

	// Check if deployment field is being updated/cleared.
	if c.deploymentTicket != "" {
		mask.Paths = append(mask.Paths, "deploymentTicket")
		if c.deploymentTicket != utils.ClearFieldValue {
			lse.DeploymentTicket = c.deploymentTicket
		} else {
			lse.DeploymentTicket = ""
		}
	}

	// Check if the tags are being deleted
	if len(c.tags) > 0 && c.tags[0] != "" {
		mask.Paths = append(mask.Paths, "tags")
		lse.Tags = c.tags
		// If any of the tags are ClearFieldValue, Delete all tags.
		if containsClearFieldValue(c.tags) {
			lse.Tags = nil
		}
	}

	// Add state mask if it was updated.
	if c.state != "" {
		lse.ResourceState = ufsUtil.ToUFSState(c.state)
		mask.Paths = append(mask.Paths, "state")
	}

	if servoSetup != "" {
		mask.Paths = append(mask.Paths, "dut.servo.setup")
		sst, ok := lab.ServoSetupType_value[servoSetup]
		if !ok {
			return nil, nil, fmt.Errorf("Invalid servo setup %s. Valid options: %s", servoSetup, cmdhelp.ServoSetupTypeAllowedValuesString())
		}
		lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo().ServoSetup = lab.ServoSetupType(sst)
	}

	if servoSerial != "" {
		mask.Paths = append(mask.Paths, "dut.servo.serial")
		lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo().ServoSerial = servoSerial
	}

	if servo != "" {
		servoHost, servoPort, err := parseServoHostnamePort(servo)
		if err != nil {
			return nil, nil, err
		}
		if servoHost != "" {
			mask.Paths = append(mask.Paths, "dut.servo.hostname")
		}
		if servoPort != int32(0) {
			mask.Paths = append(mask.Paths, "dut.servo.port")
		}
		if servoHost == utils.ClearFieldValue {
			// Clear servo if servo host is deleted.
			lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().Servo = nil
		} else {
			lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo().ServoHostname = servoHost
			lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo().ServoPort = servoPort
		}
	}

	if rpmOutlet != "" {
		mask.Paths = append(mask.Paths, "dut.rpm.outlet")
		lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetRpm().PowerunitOutlet = rpmOutlet
	}

	if rpmHost != "" {
		mask.Paths = append(mask.Paths, "dut.rpm.host")
		if rpmHost == utils.ClearFieldValue {
			// Delete rpm for the update.
			lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().Rpm = nil
		} else {
			lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetRpm().PowerunitName = rpmHost
		}
	}

	// Check if nothing is being updated. Updating with an empty mask overwrites everything.
	if len(mask.Paths) == 0 || mask.Paths[0] == "" {
		return nil, nil, cmdlib.NewQuietUsageError(c.Flags, "Nothing to update")
	}
	return lse, mask, nil
}

// containsClearFieldValue returns true if utils.ClearFieldValue is in the list.
func containsClearFieldValue(list []string) bool {
	for _, item := range list {
		if item == utils.ClearFieldValue {
			return true
		}
	}
	return false
}

// updateDeployActions updates the deploySkipActions based on boolean skip options.
func (c *updateDUT) updateDeployActions() {
	if c.deployDownloadImage {
		c.deployActions = append(c.deployActions, "stage-usb")
	}
	if c.deployInstallOS {
		c.deployActions = append(c.deployActions, "install-test-image", "update-label")
	}
	if c.deployInstallFirmware {
		c.deployActions = append(c.deployActions, "install-firmware", "verify-recovery-mode")
		if !c.deployInstallOS {
			c.deployActions = append(c.deployActions, "update-label")
		}
	}
}

// updateDUTToUFS add calls UpdateMachineLSE API with the given request.
func (c *updateDUT) updateDUTToUFS(ctx context.Context, ic ufsAPI.FleetClient, req *ufsAPI.UpdateMachineLSERequest) error {
	// Check if the host exists on UFS.
	if err := utils.PrintExistingHost(ctx, ic, req.MachineLSE.GetHostname()); err != nil {
		return err
	}
	req.MachineLSE.Name = ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, c.hostname)

	res, err := ic.UpdateMachineLSE(ctx, req)
	if err != nil {
		return err
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
	fmt.Printf("Successfully updated DUT to UFS: %s \n", res.GetName())
	return nil
}

// deployDUTToSwarming starts a re-deploy task for the given DUT.
func (c *updateDUT) deployDUTToSwarming(ctx context.Context, tc *swarming.TaskCreator, lse *ufspb.MachineLSE) error {
	var hostname, asset string
	// Using hostname because name has resource prefix
	hostname = lse.GetHostname()
	assets := lse.GetMachines()
	if len(assets) > 0 {
		asset = assets[0]
	}
	task, err := tc.DeployDut(ctx, hostname, asset, defaultSwarmingPool, c.deployTaskTimeout, c.deployActions, c.deployTags, nil)
	if err != nil {
		return err
	}
	fmt.Printf("Triggered Deploy task for DUT %s. Follow the deploy job at %s\n", c.hostname, task.TaskURL)

	return nil
}
