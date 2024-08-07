// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ccd

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	expect "github.com/google/goexpect"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cros/satlab/common/utils/executor"
)

// CCDOpenCmd contains the usage and implementation for the ccd open command
var CCDOpenCmd = &subcommands.Command{
	UsageLine: "open <sub-command>",
	ShortDesc: `Opens CCD`,
	LongDesc: `Opens CCD, enables testlab mode and resets CCD to factory settings.
	Providing servo serial is optional if only one device is connected to the host.
	SuzyQ cable is supported (must be the only one connected).`,
	CommandRun: func() subcommands.CommandRun {
		c := &ccdOpenRun{}
		c.Flags.StringVar(&c.servoSerial, "servo-serial", "", "Servo serial number")
		c.Flags.BoolVar(&c.useRmaAuth, "rmaauth", false, "Use rma_auth to open CCD")
		return c
	},
}

// ccdOpenRun struct contains the arguments needed to run CCDOpenCmd and common fields for the methods
type ccdOpenRun struct {
	subcommands.CommandRunBase
	servoSerial string
	useRmaAuth  bool

	containerName   string
	dockerPath      string
	goexpectSession *expect.GExpect
}

const (
	iterationsLimit = 50
	timeout         = 5 * time.Second
)

// reCcd is a regular expression for the GSC console prompt
var reCcd = regexp.MustCompile(`>\s`)

// Run is what is called when a user inputs the ccd open command
func (c *ccdOpenRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// innerRun handles all orchestration needed to pass appropriate clients, contexts and commands into the application
func (c *ccdOpenRun) innerRun(a subcommands.Application, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	err := c.TriggerRun(ctx, &executor.ExecCommander{})
	return err
}

// TriggerRun triggers the Run with the given information
func (c *ccdOpenRun) TriggerRun(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	if err := c.setDockerPath(); err != nil {
		return errors.Annotate(err, "set docker executable path").Err()
	}
	if c.servoSerial != "" {
		c.containerName = "gscserial-" + c.servoSerial
	} else {
		c.containerName = "gscserial"
	}
	if err := c.startDockerContainerForGscSerial(ctx, executor); err != nil {
		return errors.Annotate(err, "start docker container for gsc serial").Err()
	}
	defer func() {
		if err := c.killDockerContainerForGscSerial(ctx, executor); err != nil {
			fmt.Println(err)
		}
	}()
	if err := c.prepareCCD(ctx, executor); err != nil {
		return errors.Annotate(err, "prepare ccd").Err()
	}
	return nil
}

func (c *ccdOpenRun) setDockerPath() error {
	var err error
	c.dockerPath, err = exec.LookPath("docker")
	if err != nil {
		return errors.Annotate(err, "find the docker executable").Err()
	}
	return nil
}

func (c *ccdOpenRun) startDockerContainerForGscSerial(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	args := []string{
		c.dockerPath,
		"run",
		"-dit",
		"--name",
		c.containerName,
		"--privileged",
		"--rm",
		"-v",
		"/dev/serial:/dev/serial:ro",
		"gcr.io/chromeos-partner-moblab/satlab-serial:release",
	}
	_, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	if err != nil {
		return errors.Annotate(err, "start docker container for gsc serial").Err()
	}
	return nil
}

func (c *ccdOpenRun) killDockerContainerForGscSerial(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	args := []string{
		c.dockerPath,
		"kill",
		c.containerName,
	}
	_, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	if err != nil {
		return errors.Annotate(err, "kill docker container for gsc serial").Err()
	}
	return nil
}

func (c *ccdOpenRun) getSerialDevice(
	ctx context.Context,
	executor executor.IExecCommander,
) (string, error) {
	args := []string{
		c.dockerPath,
		"exec",
		c.containerName,
		"ls",
		"/dev/serial/by-id/",
	}
	out, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	if err != nil {
		return "", errors.Annotate(err, "get serial devices by id").Err()
	}
	serialDevices := strings.TrimRight(string(out), "\n")
	var relatedUsbHub string
	m := make(map[string]map[string]string)
	for _, line := range strings.Split(serialDevices, "\n") {
		if strings.Contains(line, "-if00-") {
			args = []string{
				c.dockerPath,
				"exec",
				c.containerName,
				"readlink",
				"-f",
				"/dev/serial/by-id/" + line,
			}
			out, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
			if err != nil {
				return "", errors.Annotate(err, "readlink").Err()
			}
			var ttyUSB = strings.TrimRight(string(out), "\n\t")

			args = []string{
				c.dockerPath,
				"exec",
				c.containerName,
				"udevadm",
				"info",
				"-q",
				"path",
				"-n",
				ttyUSB,
			}
			out, err = executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
			if err != nil {
				return "", errors.Annotate(err, "udevadm").Err()
			}
			var reudevadm = regexp.MustCompile(`usb\d+/(\d+-\d+)/`)
			match := reudevadm.FindStringSubmatch(strings.TrimRight(string(out), "\n\t"))
			if match == nil {
				return "", errors.New("USB hub id does not match.")
			}
			usbHub := match[1]

			if m[usbHub] == nil {
				m[usbHub] = make(map[string]string)
			}
			var reServo = regexp.MustCompile(`(SERVO.+)-if00-.+`)
			var reGSC = regexp.MustCompile(`Cr50|Ti50`)
			if match := reServo.FindStringSubmatch(line); match != nil {
				m[usbHub]["servo_serial"] = match[1]
				if c.servoSerial != "" && match[1] == c.servoSerial {
					relatedUsbHub = usbHub
				}
			} else if match = reGSC.FindStringSubmatch(line); match != nil {
				m[usbHub]["gsc_serial_dev"] = ttyUSB
			}
		}
	}
	serial_info := ""
	servoSerialMatch := false
	for k, v := range m {
		if relatedUsbHub == "" && len(m) == 1 {
			relatedUsbHub = k
		}
		if v["servo_serial"] == c.servoSerial {
			servoSerialMatch = true
		}
		serial_info = serial_info + fmt.Sprintf("USB hub %s: servo serial: %q, GSC serial device: %s\n", k, v["servo_serial"], v["gsc_serial_dev"])
	}
	if !servoSerialMatch {
		return "", errors.New("Provided servo serial not found. Detected devices:\n" + serial_info)
	}
	if relatedUsbHub == "" && len(m) > 1 {
		return "", errors.New("More than one supported device detected. Please provide -servo-serial parameter:\n" + serial_info)
	}
	if gscSerialDev, ok := m[relatedUsbHub]["gsc_serial_dev"]; ok {
		return gscSerialDev, nil
	} else {
		return "", errors.New("No GSC serial device detected.")
	}
}

func (c *ccdOpenRun) prepareCCD(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	var err error
	c.goexpectSession, _, err = expect.Spawn("docker attach "+c.containerName, -1)
	if err != nil {
		return errors.Annotate(err, "spawn expect session").Err()
	}

	defer func() {
		if err := c.goexpectSession.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	port, err := c.getSerialDevice(ctx, executor)
	if err != nil {
		return errors.Annotate(err, "get serial device").Err()
	}
	if err := c.prepareTerminal(port); err != nil {
		return errors.Annotate(err, "prepare terminal").Err()
	}
	ccdOpened, err := c.checkIfCcdOpened()
	if err != nil {
		return errors.Annotate(err, "check if ccd is opened").Err()
	}
	if !ccdOpened {
		if c.useRmaAuth {
			if err := c.getRmaAuthChallenge(); err != nil {
				return errors.Annotate(err, "get rma_auth challenge").Err()
			}
			unlockCode, err := c.provideUnlockCode()
			if err != nil {
				return errors.Annotate(err, "check if ccd opened").Err()
			}
			err = c.openCcdWithRmaAuth(unlockCode)
			if err != nil {
				return errors.Annotate(err, "run rma_auth").Err()
			}
		} else {
			err = c.runCcdOpen()
			if err != nil {
				return errors.Annotate(err, "run ccd open").Err()
			}
		}
	}
	testlabEnabled, err := c.checkIfTestlabEnabled()
	if err != nil {
		return errors.Annotate(err, "check if testlab mode is enabled").Err()
	}
	if !testlabEnabled {
		err = c.runCcdTestlabEnable()
		if err != nil {
			return errors.Annotate(err, "enable testlab mode").Err()
		}
	}
	if err := c.runCcdResetFactory(); err != nil {
		return errors.Annotate(err, "reset ccd to factory settings").Err()
	}
	return nil
}

func (c *ccdOpenRun) prepareTerminal(port string) error {
	_, _, err := c.goexpectSession.Expect(regexp.MustCompile(`/ # `), timeout)
	if err != nil {
		return errors.Annotate(err, "wait for sh prompt").Err()
	}

	if err := c.goexpectSession.Send("picocom " + port + "\n"); err != nil {
		return errors.Annotate(err, "send picocom command").Err()
	}
	re := regexp.MustCompile(`Terminal ready`)
	for i := 0; i < 3; i++ {
		_, _, err = c.goexpectSession.Expect(re, 1*time.Second)
		if err == nil {
			break
		}
	}
	if err != nil {
		return errors.Annotate(err, "wait for terminal ready").Err()
	}

	for i := 0; i < 3; i++ {
		if err := c.goexpectSession.Send("\n"); err != nil {
			return errors.Annotate(err, "send a new line").Err()
		}
		_, _, err = c.goexpectSession.Expect(reCcd, 1*time.Second)
		if err == nil {
			break
		}
	}
	if err != nil {
		return errors.Annotate(err, "wait for gsc serial prompt").Err()
	}
	return nil
}

func (c *ccdOpenRun) checkIfCcdOpened() (bool, error) {
	if err := c.goexpectSession.Send("ccd\n"); err != nil {
		return false, errors.Annotate(err, "send ccd command").Err()
	}
	output, _, err := c.goexpectSession.Expect(reCcd, timeout)
	if err != nil {
		return false, errors.Annotate(err, "expect output from ccd command").Err()
	}
	reccdstate := regexp.MustCompile(`State: (\w+)`)
	match := reccdstate.FindStringSubmatch(output)
	if match == nil {
		return false, errors.New("CCD state does not match")
	}
	fmt.Println("CCD state: " + match[1])
	switch match[1] {
	case "Opened":
		return true, nil
	case "Locked":
		return false, nil
	case "Unlocked":
		return false, nil
	default:
		return false, errors.New("CCD state does not match")
	}
}

func (c *ccdOpenRun) getRmaAuthChallenge() error {
	if err := c.goexpectSession.Send("rma_auth\n"); err != nil {
		return errors.Annotate(err, "send rma_auth command").Err()
	}
	output, _, err := c.goexpectSession.Expect(reCcd, timeout)
	if err != nil {
		return errors.Annotate(err, "expect output from rma_auth command").Err()
	}
	rechallenge := regexp.MustCompile(`generated challenge:\s+([\s0-9A-Z]{40,})\s`)
	match := rechallenge.FindStringSubmatch(output)
	if match == nil {
		return errors.New("Cannot parse rma_auth challenge.")
	}
	// Remove all spaces from the challenge
	challenge := strings.ReplaceAll(match[1], " ", "")
	fmt.Println("Follow this link to generate unlock code:")
	url := "https://www.google.com/chromeos/partner/console/cr50reset?challenge=" + challenge
	fmt.Println(url)
	return nil
}

func (c *ccdOpenRun) provideUnlockCode() (string, error) {
	var unlockCode string
	fmt.Print("Enter unlock code (leave empty to skip): ")
	fmt.Scanln(&unlockCode)
	if !regexp.MustCompile(`[A-Z0-9]{8}`).MatchString(unlockCode) {
		return "", errors.New("Invalid unlock code.")
	}
	return unlockCode, nil
}

func (c *ccdOpenRun) openCcdWithRmaAuth(unlockCode string) error {
	if err := c.goexpectSession.Send("rma_auth " + unlockCode + "\n"); err != nil {
		return errors.Annotate(err, "send rma_auth command with unlock code").Err()
	}
	output, _, err := c.goexpectSession.Expect(reCcd, timeout)
	if err != nil {
		return errors.Annotate(err, "expect output from rma_auth command").Err()
	}
	if regexp.MustCompile(`CCD Opened|Auth code match`).MatchString(string(output)) {
		fmt.Println("CCD Opened")
	} else if regexp.MustCompile(`Auth code does not match`).MatchString(string(output)) {
		return errors.New("Auth code does not match.")
	} else {
		return errors.New("Unknown error.")
	}
	return nil
}

func powerButtonAlert() {
	fmt.Print("You may be asked to press the physical power button multiple times. Follow the instructions.")
	for i := 0; i < 4; i++ {
		fmt.Print(".")
		time.Sleep(time.Second)
	}
	fmt.Print("\n")
}

func (c *ccdOpenRun) runCcdOpen() error {
	powerButtonAlert()
	if err := c.goexpectSession.Send("ccd open\n"); err != nil {
		return errors.Annotate(err, "send ccd open command").Err()
	}
	waitTimeout := 20 * time.Second
	reCcdOpen := regexp.MustCompile(`(Press the physical button now|PP press counted|[Tt]imeout|[Oo]pened|Busy)`)
	for i := 0; i < iterationsLimit; i++ {
		output, _, err := c.goexpectSession.Expect(reCcdOpen, waitTimeout)
		if err != nil {
			return errors.Annotate(err, "wait for output from ccd open command").Err()
		} else if regexp.MustCompile(`[Oo]pened`).MatchString(string(output)) {
			fmt.Println("CCD opened.")
			break
		} else if regexp.MustCompile(`PP press counted`).MatchString(string(output)) {
			fmt.Println("PP press counted.")
			waitTimeout = 120 * time.Second
		} else if regexp.MustCompile(`Press the physical button now`).MatchString(string(output)) {
			fmt.Println("Press the physical button now!")
			waitTimeout = 20 * time.Second
		} else if regexp.MustCompile(`[Tt]imeout`).MatchString(string(output)) {
			return errors.New("Timeout waiting for power button!")
		} else if regexp.MustCompile(`Busy`).MatchString(string(output)) {
			return errors.New("CCD is busy.")
		}
	}
	return nil
}

func (c *ccdOpenRun) checkIfTestlabEnabled() (bool, error) {
	if err := c.goexpectSession.Send("ccd testlab\n"); err != nil {
		return false, errors.Annotate(err, "send ccd testlab command").Err()
	}
	output, _, err := c.goexpectSession.Expect(reCcd, timeout)
	if err != nil {
		return false, errors.Annotate(err, "expect output from ccd testlab command").Err()
	}
	reTestlabMode := regexp.MustCompile(`mode\s(\w+)`)
	match := reTestlabMode.FindStringSubmatch(output)
	if match == nil {
		return false, errors.New("CCD testlab mode does not match.")
	}
	fmt.Println("CCD testlab mode: " + match[1])
	switch match[1] {
	case "enabled":
		return true, nil
	case "disabled":
		return false, nil
	default:
		return false, errors.New("CCD testlab mode does not match.")
	}
}

func (c *ccdOpenRun) runCcdTestlabEnable() error {
	powerButtonAlert()
	testlabEnabled := false
	if err := c.goexpectSession.Send("ccd testlab enable\n"); err != nil {
		return errors.Annotate(err, "send ccd testlab enable command").Err()
	}
	reTestlab := regexp.MustCompile(`(Press the physical button now|PP press counted|Updating testlab to true|CCD test lab mode enabled)`)
	for i := 0; i < iterationsLimit; i++ {
		output, _, err := c.goexpectSession.Expect(reTestlab, timeout)
		if err != nil {
			return errors.Annotate(err, "expect output from ccd testlab enable command").Err()
		} else if regexp.MustCompile(`Updating testlab to true|CCD test lab mode enabled`).MatchString(string(output)) {
			fmt.Println("CCD testlab mode enabled.")
			testlabEnabled = true
			break
		} else if regexp.MustCompile(`PP press counted`).MatchString(string(output)) {
			fmt.Println("PP press counted.")
		} else if regexp.MustCompile(`Press the physical button now`).MatchString(string(output)) {
			fmt.Println("Press the physical button now!")
		}
	}
	if !testlabEnabled {
		return errors.New("Enabling CCD testlab mode failed.")
	}
	return nil
}

func (c *ccdOpenRun) runCcdResetFactory() error {
	if err := c.goexpectSession.Send("ccd reset factory\n"); err != nil {
		return errors.Annotate(err, "send ccd reset factory command").Err()
	}
	_, _, err := c.goexpectSession.Expect(reCcd, timeout)
	if err != nil {
		return errors.Annotate(err, "expect output from ccd reset factory command").Err()
	}

	if err := c.goexpectSession.Send("ccd\n"); err != nil {
		return errors.Annotate(err, "send ccd command").Err()
	}
	output, _, err := c.goexpectSession.Expect(reCcd, timeout)
	if err != nil {
		return errors.Annotate(err, "expect output from ccd command").Err()
	}
	if strings.Contains(string(output), "IfOpened") {
		return errors.New("ccd reset factory command failed.")
	}
	fmt.Println("Resetting CCD to factory settings successful.")
	return nil
}
