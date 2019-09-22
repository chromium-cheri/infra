// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"encoding/csv"
	"fmt"
	"io/ioutil"
	"os"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/site"
	"infra/cmd/skylab/internal/userinput"
	"infra/libs/skylab/inventory"
)

// AddDut subcommand: add a new DUT to inventory and prepare it for tasks.
var AddDut = &subcommands.Command{
	UsageLine: "add-dut [FLAGS...]",
	ShortDesc: "add a new DUT",
	LongDesc: `Add and a new DUT to the inventory and prepare it for tasks.

The default flags prepare the DUT by installing a stable firmware and OS image
to the DUT. These steps may be skipped via flags.
A repair task to validate DUT deployment is aleways triggered after DUT
addition.

By default, this subcommand opens up your favourite text editor to enter the
specs for the new DUT. Use -new-specs-file to run non-interactively.`,
	CommandRun: func() subcommands.CommandRun {
		c := &addDutRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.newSpecsFile, "specs-file", "",
			`Path to a file containing DUT inventory specification.
This file must contain one inventory.DeviceUnderTest JSON-encoded protobuf
message.

The JSON-encoding for protobuf messages is described at
https://developers.google.com/protocol-buffers/docs/proto3#json

The protobuf definition of inventory.DeviceUnderTest is part of
https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/libs/skylab/inventory/device.proto`)
		c.Flags.BoolVar(&c.tail, "tail", false, "Wait for the deployment task to complete.")

		c.Flags.BoolVar(&c.skipInstallOS, "skip-install-os", false, "Do not install a stable OS image on the DUT.")
		c.Flags.BoolVar(&c.skipInstallFirmware, "skip-install-firmware", false, "Do not install a stable firmware on the DUT.")
		c.Flags.BoolVar(&c.skipImageDownload, "skip-image-download", false, `Some DUT preparation steps require downloading OS image onto an external drive
connected to the DUT. This flag disables the download, instead using whatever
image is already downloaded onto the external drive.`)
		c.Flags.BoolVar(&c.mcsv, "m", false, `interpret the specs file as a CSV of DUT descriptions.`)
		return c
	},
}

var mcsvFields = []string{
	"host",
	"board",
	"model",
	"servo_host",
	"servo_port",
	"servo_serial",
	"powerunit_hostname",
	"powerunit_outlet",
}

const mcsvFieldsPrompt = `host,board,model,servo_host,servo_port,servo_serial,powerunit_hostname,powerunit_outlet`

type mcsvRecord struct {
	host              string
	board             string
	model             string
	servoHost         string
	servoPort         string
	servoSerial       string
	powerunitHostname string
	powerunitOutlet   string
}

func validateMcsvRecord(rec *mcsvRecord) error {
	if rec.host == "" {
		return errors.New("host cannot be empty")
	}
	if rec.board == "" {
		return errors.New("board cannot be empty")
	}
	if rec.model == "" {
		return errors.New("model cannot be empty")
	}
	if rec.servoHost == "" {
		return errors.New("servo_host cannot be empty")
	}
	if rec.servoPort == "" {
		return errors.New("servo_port cannot be empty")
	}
	if rec.servoSerial == "" {
		return errors.New("servo_serial cannot be empty")
	}
	if rec.powerunitHostname == "" {
		return errors.New("powerunit_hostname cannot be empty")
	}
	if rec.powerunitOutlet == "" {
		return errors.New("powerunit_outlet cannot be empty")
	}
	return nil
}

type addDutRun struct {
	subcommands.CommandRunBase
	authFlags    authcli.Flags
	envFlags     envFlags
	newSpecsFile string
	tail         bool
	mcsv         bool

	skipInstallOS       bool
	skipInstallFirmware bool
	skipImageDownload   bool
}

// Run implements the subcommands.CommandRun interface.
func (c *addDutRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *addDutRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var specs []*inventory.DeviceUnderTest
	var err error
	if len(args) > 0 {
		return NewUsageError(c.Flags, "unexpected positional args: %s", args)
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := newHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.AdminService,
		Options: site.DefaultPRPCOptions,
	})

	if c.mcsv {
		specs, err = getMCSVSpecs(c.newSpecsFile)
	} else {
		var s *inventory.DeviceUnderTest
		s, err = c.getSpecs(a)
		specs = []*inventory.DeviceUnderTest{s}
	}
	if err != nil {
		return err
	}

	for _, spec := range specs {
		setIgnoredID(spec)
	}

	deploymentID, err := c.triggerDeploy(ctx, ic, specs)
	if err != nil {
		return err
	}
	ds, err := ic.GetDeploymentStatus(ctx, &fleet.GetDeploymentStatusRequest{DeploymentId: deploymentID})
	if err != nil {
		return err
	}
	if err := printDeploymentStatus(a.GetOut(), deploymentID, ds); err != nil {
		return err
	}

	if c.tail {
		return tailDeployment(ctx, a.GetOut(), ic, deploymentID, ds)
	}
	return nil
}

const (
	addDUTHelpText = `* All [PLACEHOLDER] values must be replaced with real values, or those fields
	must be deleted.
* By default, a valid servo_port is auto-generated that is unique to the given
	servo_host. You can force a specific servo_port to be used by supplying it as
	an attribute.`

	addDUTInitialSpecs = `{
	"common": {
		"attributes": [
			{
				"key": "servo_host",
				"value": "[PLACEHOLDER] Unqualified hostname of the servohost"
			},
			{
				"key": "servo_serial",
				"value": "[PLACEHOLDER] serial number of servo"
			}
		],
		"environment": "ENVIRONMENT_PROD",
		"hostname": "[PLACEHOLDER] Required: unqualified hostname of the host",
		"id": "[IGNORED]. Do not edit (crbug.com/950553). ID is auto-generated.",
		"labels": {
			"board": "[PLACEHOLDER] board of the DUT (roughly identifies the portage overlay the OS images come from)",
			"criticalPools": [
				"DUT_POOL_SUITES"
			],
			"model": "[PLACEHOLDER] model of the DUT (roughly identifies the DUT hardware variant)"
		}
  }
}`
	placeholderTag = "[PLACEHOLDER]"
)

// getSpecs parses the DeviceUnderTest from specsFile, or from the user.
//
// If c.specsFile is provided, it is parsed.
// If c.specsFile is "", getSpecs() obtains the specs interactively from the user.
func (c *addDutRun) getSpecs(a subcommands.Application) (*inventory.DeviceUnderTest, error) {
	if c.newSpecsFile != "" {
		return parseSpecsFile(c.newSpecsFile)
	}
	template := mustParseSpec(addDUTInitialSpecs)
	specs, err := userinput.GetDeviceSpecs(template, addDUTHelpText, userinput.CLIPrompt(a.GetOut(), os.Stdin, true), ensureNoPlaceholderValues)
	if err != nil {
		return nil, err
	}
	return specs, nil
}

func serializeMany(specs []*inventory.DeviceUnderTest) ([][]byte, error) {
	var out [][]byte
	for _, spec := range specs {
		serialized, err := proto.Marshal(spec.GetCommon())
		if err != nil {
			return nil, err
		}
		out = append(out, serialized)
	}
	return out, nil
}

// triggerDeploy kicks off a DeployDut attempt via crosskylabadmin.
//
// This function returns the deployment task ID for the attempt.
func (c *addDutRun) triggerDeploy(ctx context.Context, ic fleet.InventoryClient, specs []*inventory.DeviceUnderTest) (string, error) {
	serialized, err := serializeMany(specs)
	if err != nil {
		return "", errors.Annotate(err, "trigger deploy").Err()
	}

	resp, err := ic.DeployDut(ctx, &fleet.DeployDutRequest{
		NewSpecs: serialized,
		Actions: &fleet.DutDeploymentActions{
			StageImageToUsb:  c.stageImageToUsb(),
			InstallFirmware:  !c.skipInstallFirmware,
			InstallTestImage: !c.skipInstallOS,
		},
		Options: &fleet.DutDeploymentOptions{
			AssignServoPortIfMissing: true,
		},
	})
	if err != nil {
		return "", errors.Annotate(err, "trigger deploy").Err()
	}
	return resp.GetDeploymentId(), nil
}

func (c *addDutRun) stageImageToUsb() bool {
	if c.skipInstallOS && c.skipInstallFirmware {
		return false
	}
	return !c.skipImageDownload
}

func ensureNoPlaceholderValues(specs *inventory.DeviceUnderTest) error {
	if strings.Contains(proto.MarshalTextString(specs), placeholderTag) {
		return errors.Reason(fmt.Sprintf("%s values not updated", placeholderTag)).Err()
	}
	return nil
}

func setIgnoredID(specs *inventory.DeviceUnderTest) {
	// TODO(crbug/950553) Will be ignored by crosskylabadmin, but must be included.
	v := "IGNORED"
	if specs.Common == nil {
		specs.Common = &inventory.CommonDeviceSpecs{}
	}
	specs.Common.Id = &v
}

// mustParseSpec parses the given JSON-encoded inventory.DeviceUnderTest
//
// This function panic()s on errors.
func mustParseSpec(text string) *inventory.DeviceUnderTest {
	var spec inventory.DeviceUnderTest
	if err := jsonpb.Unmarshal(strings.NewReader(text), &spec); err != nil {
		panic(fmt.Sprintf("internal error - failed to parse spec: %s", err))
	}
	return &spec
}

func getMCSVSpecs(specsFile string) ([]*inventory.DeviceUnderTest, error) {
	var text string
	if specsFile == "" {
		rawText, err := userinput.TextEditorInput([]byte(mcsvFieldsPrompt), `minimal-dutspecs.*.csv`)
		if err != nil {
			return nil, err
		}
		text = string(rawText)
	} else {
		rawText, err := ioutil.ReadFile(specsFile)
		if err != nil {
			return nil, err
		}
		text = string(rawText)
	}
	if text == "" {
		return nil, errors.New(`mcsv file cannot be empty`)
	}
	return parseMCSV(text)
}

// parseMCSV takes a file in MCSV format and converts it into a list of inventory.DeviceUnderTest's
func parseMCSV(text string) ([]*inventory.DeviceUnderTest, error) {
	var out []*inventory.DeviceUnderTest
	var observedHeader []string

	effectiveHeader := mcsvFields

	reader := strings.NewReader(text)
	csvReader := csv.NewReader(reader)

	for linum := 1; ; linum++ {
		rec, err := csvReader.Read()
		if err != nil {
			e := errors.Annotate(err, fmt.Sprintf("malformed csv line %d", linum)).Err()
			return nil, e
		}
		// if linum is 1, determine whether this is a header
		if linum == 1 {
			// TODO(gregorynisbet): more thorough sanity testing to see if the first line
			// is a header
			if len(rec) == 0 {
				return nil, errors.New(`first line must be header or data and cannot be blank`)
			}
			// if the first entry is host, assume that we are dealing with a header
			if rec[0] == "host" {
				effectiveHeader = rec
				observedHeader = rec
				err := validateSameStringArray(mcsvFields, observedHeader)
				if err != nil {
					return nil, err
				}
				continue
			}
			mcsvRecord, err := parseMcsvRecord(effectiveHeader, rec)
			if err != nil {
				return nil, errors.Annotate(err, fmt.Sprintf(`malformed entry for csv file on line %d`, linum)).Err()
			}
			err = validateMcsvRecord(mcsvRecord)
			if err != nil {
				return nil, errors.Annotate(err, fmt.Sprintf(`nonconforming entry for csv file on line %d`, linum)).Err()
			}
			dut, err := deviceUnderTestOfMcsvRecord(mcsvRecord)
			if err != nil {
				return nil, errors.Annotate(err, fmt.Sprintf(`internal error for csv file on line %d`, linum)).Err()
			}
			out = append(out, dut)
			continue
		}
		// an empty line is not an error, just skip it
		if len(rec) == 0 {
			continue
		}
	}
}

func parseMcsvRecord(header []string, rec []string) (*mcsvRecord, error) {
	var out *mcsvRecord
	if len(header) != len(rec) {
		return nil, errors.New(fmt.Sprintf("length mismatch: expected (%d) actual (%d)", len(header), len(rec)))
	}
	for i := range header {
		name := header[i]
		value := rec[i]
		if value == "" {
			return nil, errors.New(fmt.Sprintf(`value at position %d cannot be empty`, i))
		}
		switch name {
		case "host":
			if out.host == "" {
				out.host = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field host at position %d`, i))
			}
		case "model":
			if out.model == "" {
				out.model = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field model at position %d`, i))
			}
		case "board":
			if out.model == "" {
				out.board = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field board at position %d`, i))
			}
		case "servo_host", "servoHost":
			if out.servoHost == "" {
				out.servoHost = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field servo_host at position %d`, i))
			}
		case "servo_port", "servoPort":
			if out.servoHost == "" {
				out.servoHost = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field servo_port at position %d`, i))
			}
		case "servo_serial", "servoSerial":
			if out.servoSerial == "" {
				out.servoSerial = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field servo_serial at position %d`, i))
			}
		case "powerunit_hostname", "powerunitHostname":
			if out.powerunitHostname == "" {
				out.powerunitHostname = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field powerunit_hostname at position %d`, i))
			}
		case "powerunit_outlet", "powerunitOutlet":
			if out.powerunitOutlet == "" {
				out.powerunitOutlet = value
			} else {
				return nil, errors.New(fmt.Sprintf(`duplicate field powerunit_outlet at position %d`, i))
			}
		default:
			return nil, errors.New(fmt.Sprintf(`unknown field: %s`, name))
		}
	}
	return out, nil
}

func dutAddAttribute(dut *inventory.DeviceUnderTest, key string, value string) error {
	var kv *inventory.KeyValue
	kv.Key = &key
	kv.Value = &value
	dut.Common.Attributes = append(dut.Common.Attributes, kv)
	return nil
}

func deviceUnderTestOfMcsvRecord(rec *mcsvRecord) (*inventory.DeviceUnderTest, error) {
	var out *inventory.DeviceUnderTest
	// hostname
	out.Common.Hostname = &rec.host
	// board
	out.Common.Labels.Board = &rec.board
	// model
	out.Common.Labels.Model = &rec.model
	// servoHost
	if err := dutAddAttribute(out, `servo_host`, rec.servoHost); err != nil {
		return nil, err
	}
	// servoPort
	if err := dutAddAttribute(out, `servo_port`, rec.servoPort); err != nil {
		return nil, err
	}
	// servoSerial
	if err := dutAddAttribute(out, `servo_serial`, rec.servoSerial); err != nil {
		return nil, err
	}
	// powerunitHostname
	if err := dutAddAttribute(out, `powerunit_hostname`, rec.powerunitHostname); err != nil {
		return nil, err
	}
	// powerunitOutlet
	if err := dutAddAttribute(out, `powerunit_outlet`, rec.powerunitOutlet); err != nil {
		return nil, err
	}
	return out, nil
}

func validateSameStringArray(expected []string, actual []string) error {
	if len(expected) != len(actual) {
	}
	for i, e := range expected {
		a := actual[i]
		if e != a {
			// TODO(gregorynisbet) -- what if the strings are too long?
			return errors.New(fmt.Sprintf("item mismatch at position (%d) expected (%s) got (%s)", i, e, a))
		}
	}
	return nil
}
