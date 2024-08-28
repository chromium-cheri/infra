// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package peripherals

import (
	"fmt"
	"regexp"
	"strings"
	"syscall"

	"github.com/maruel/subcommands"
	"golang.org/x/term"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	lab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	rpc "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/util"
)

// PasswordReader represents a password input from some data source.
//
// error is nil if a password was successfully read.
type PasswordReader interface {
	ReadPassword() (pw string, err error)
}

type StdInPasswordReader struct {
}

func (pr StdInPasswordReader) ReadPassword() (pw string, err error) {
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return "", errors.New("failed to read password")
	}
	return string(bytePassword), nil
}

// IsValidPassword ensures a string is a valid CSME password [1]
// that is, it should be between 8-32 characters long and
// contain at least:
//
//   - one upper-case letter
//
//   - one lower-case letter
//
//   - one digit
//
//   - and one special character.
//
//     Additionally, we also check that the password *only* contains
//     alphanumeric characters or symbols.
//
//     If the password is not valid, any errors are returned,
//     else an empty array is returned.
//
// [1]: https://www.intel.com/content/www/us/en/docs/active-management-technology/developer-guide/2021/intel-amt-basic-concepts.html#GUID-1B453671-5FB9-44F5-A4CD-CFF6473B9695
func IsValidPassword(pw string) []string {
	var errStrs []string
	if len(pw) < 8 || len(pw) > 32 {
		errStrs = append(errStrs, "password must be between 8-32 chars long")
	}
	hasUpperCase := regexp.MustCompile(`[A-Z]`).MatchString
	if !hasUpperCase(pw) {
		errStrs = append(errStrs, "password must contain at least one upper-case letter")
	}
	hasLowerCase := regexp.MustCompile(`[a-z]`).MatchString
	if !hasLowerCase(pw) {
		errStrs = append(errStrs, "password must contain at least one lower-case letter")
	}
	hasDigit := regexp.MustCompile(`\d`).MatchString
	if !hasDigit(pw) {
		errStrs = append(errStrs, "password must contain at least one digit")
	}
	hasSpecialChar := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString
	if !hasSpecialChar(pw) {
		errStrs = append(errStrs, "password must contain at least one special char")
	}
	hasInvalidChar := regexp.MustCompile(`[^\w-._!"'#%&,:;<>=@{}~\$\(\)\*\+\/\\\?\[\]\^\|]+`)
	if len(hasInvalidChar.FindAllString(pw, -1)) != 0 {
		errStrs = append(errStrs, "password must only contain alphanumeric characters or symbols")
	}
	return errStrs
}

var (
	AddPeripheralAMTCmd    = amtManagerCmd(actionAdd)
	DeletePeripheralAMTCmd = amtManagerCmd(actionDelete)
)

// amtManagerCmd creates a command for adding, removing or updating AMT details for a DUT.
func amtManagerCmd(mode action) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "peripheral-amt -dut {DUT name} -amt-hostname {amt hostname}",
		ShortDesc: "Manage AMT details for a DUT",
		LongDesc:  cmdhelp.ManagePeripheralAMTLongDesc,
		CommandRun: func() subcommands.CommandRun {
			c := manageAmtManagerCmd{mode: mode}
			c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
			c.envFlags.Register(&c.Flags)
			c.commonFlags.Register(&c.Flags)

			c.Flags.StringVar(&c.dutName, "dut", "", "DUT name to update")
			c.Flags.StringVar(&c.amtHostname, "amt-hostname", "", "AMT hostname.")
			return &c
		},
	}
}

// manageAmtManagerCmd supports adding or deleting Intel AMT (vPro).
type manageAmtManagerCmd struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
	pr          PasswordReader

	dutName     string
	amtHostname string
	amtObj      *lab.AMTManager

	mode action
}

// Run executes the AMT management subcommand.
func (c *manageAmtManagerCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.run(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// run implements the core logic for Run.
func (c *manageAmtManagerCmd) run(a subcommands.Application, args []string, env subcommands.Env) error {
	c.pr = new(StdInPasswordReader)
	if err := c.cleanAndValidateFlags(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, util.OSNamespace)

	//TODO: This block appears in multiple files.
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

	lse, err := client.GetMachineLSE(ctx, &rpc.GetMachineLSERequest{
		Name: util.AddPrefix(util.MachineLSECollection, c.dutName),
	})
	if err != nil {
		return err
	}
	if err := utils.IsDUT(lse); err != nil {
		return errors.Annotate(err, "not a dut").Err()
	}

	if c.commonFlags.Verbose() {
		fmt.Println("New AMT manager", c.amtObj)
	}

	peripherals := lse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	peripherals.AmtManager = c.amtObj

	_, err = client.UpdateMachineLSE(ctx, &rpc.UpdateMachineLSERequest{MachineLSE: lse})
	return err
}

// cleanAndValidateFlags returns and error with the results of all validations.
func (c *manageAmtManagerCmd) cleanAndValidateFlags() error {
	var errStrs []string
	c.dutName = strings.TrimSpace(c.dutName)
	if len(c.dutName) == 0 {
		errStrs = append(errStrs, errDUTMissing)
	}
	// Set the amtObj based on action.
	switch c.mode {
	case actionAdd:
		c.amtHostname = strings.TrimSpace(c.amtHostname)
		if c.amtHostname == "" {
			errStrs = append(errStrs, "'-amt-hostname' is required")
		}

		fmt.Println("Enter AMT password: ")
		pw, err := c.pr.ReadPassword()
		if err != nil {
			errStrs = append(errStrs, err.Error())
		} else {
			errStrs = append(errStrs, IsValidPassword(pw)...)
		}

		c.amtObj = &lab.AMTManager{Hostname: c.amtHostname, Password: pw}
	case actionDelete:
		c.amtObj = nil
	default:
		return errors.Reason("unknown action: %d", c.mode).Err()
	}
	return c.checkErrStr(errStrs)
}

func (c *manageAmtManagerCmd) checkErrStr(errStrs []string) error {
	if len(errStrs) == 0 {
		return nil
	}
	return cmdlib.NewQuietUsageError(c.Flags, fmt.Sprintf("Wrong usage!!\n%s", strings.Join(errStrs, "\n")))
}
