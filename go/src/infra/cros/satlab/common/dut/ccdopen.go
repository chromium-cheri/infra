// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

// import (
// 	"context"
// 	"fmt"
// 	"os/exec"
// 	"regexp"
// 	"strings"
// 	"time"

// 	expect "github.com/google/goexpect"

// 	"go.chromium.org/luci/common/errors"

// 	"infra/cros/satlab/common/paths"
// 	"infra/cros/satlab/common/utils/executor"
// )

// const (
//     timeout = 5 * time.Second
//     bufferSize = 8192
// )

// var reCcd = regexp.MustCompile(`>\s`)

// // CcdOpenDUT contains fields necessary to open DUT's CCD
// type CcdOpenDUT struct {
// 	// Serial number of the servo.
// 	servoSerial string
// 	useRmaAuth bool

// 	containerName string
// 	goexpectSession *expect.GExpect
// }

// // TriggerRun
// func (c *CcdOpenDUT) TriggerRun(
// 	ctx context.Context,
// 	executor executor.IExecCommander,
// ) error {
// 	// execute: add -rmaauth bool or -getchallenge -unlockkey=
// 	//   prepareTerminal
// 	//   checkCcdState
// 	//   rma_auth/ccdopen: getRmaAuthChallenge -> provideUnlockCode -> rmaAuth(UnlockCode)

// 	fmt.Println("common/dut/ccdopen.go: TriggerRun" + c.servoSerial)

// 	c.containerName = "serial-" + c.servoSerial

// 	c.startDockerContainerForGscSerial(ctx, executor)
// 	c.prepareCCD(ctx, executor)
// 	return nil
// }

// // error handling
// // cli option for rma
// // verify serial device
// // verify unlock code

// func (c *CcdOpenDUT) startDockerContainerForGscSerial(
// 	ctx context.Context,
// 	executor executor.IExecCommander,
// ) error {
// 	args := []string{
// 		paths.DockerPath,
// 		"kill",
// 		c.containerName,
// 	}
// 	executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))

// 	args = []string{
// 		paths.DockerPath,
// 		"run",
// 		"-dit",
// 		"--name",
// 		c.containerName,
// 		"--privileged",
// 		"--rm",
// 		"-v",
// 		"/dev/serial:/dev/serial:ro",
// 		"gcr.io/chromeos-partner-moblab/satlab-serial:release",
// 	}

// 	_, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
// 	if err != nil {
// 		return errors.Annotate(err, "start docker container for gsc serial").Err()
// 	}
// 	return nil
// }

// func (c *CcdOpenDUT) getSerialDevice(
// 	ctx context.Context,
// 	executor executor.IExecCommander,
// ) (string, error) {
// 	args := []string{
// 		paths.DockerPath,
// 		"exec",
// 		c.containerName,
// 		"ls",
// 		"/dev/serial/by-id/",
// 	}
// 	out, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
// 	if err != nil {
// 		return "", errors.Annotate(err, "get serial devices by id").Err()
// 	}
// 	serialDevices := strings.TrimRight(string(out), "\n")

// 	var relatedUsbHub string
// 	m := make(map[string]map[string]string)
// 	for _, line := range strings.Split(serialDevices, "\n") {
// 		if strings.Contains(line, "-if00-") {
//             fmt.Println(line)
// 			args = []string{
// 				paths.DockerPath,
// 				"exec",
// 				c.containerName,
// 				"readlink",
// 				"-f",
// 				"/dev/serial/by-id/" + line,
// 			}
// 			out, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
// 			if err != nil {
// 				return "", errors.Annotate(err, "readlink").Err()
// 			}
// 			var ttyUSB = strings.TrimRight(string(out), "\n\t")
// 			fmt.Println(ttyUSB)

// 			args = []string{
// 				paths.DockerPath,
// 				"exec",
// 				c.containerName,
// 				"udevadm",
// 				"info",
// 				"-q",
// 				"path",
// 				"-n",
// 				ttyUSB,
// 			}
// 			out, err = executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
// 			if err != nil {
// 				return "", errors.Annotate(err, "udevadm").Err()
// 			}
// 			// outp := strings.TrimRight(string(out), "\n\t")
// 			var reudevadm = regexp.MustCompile(`usb\d+/(\d+-\d+)/`)
// 			match := reudevadm.FindStringSubmatch(strings.TrimRight(string(out), "\n\t"))
// 			if match == nil {
// 				return "", errors.New("USB hub id does not match")
// 			}
// 			usbHub := match[1]

// 			if m[usbHub] == nil {
// 				m[usbHub] = make(map[string]string)
// 			}
// 			var reServo = regexp.MustCompile(`(SERVO.+)-if00-.+`)
// 			var reGSC = regexp.MustCompile(`Cr50|Ti50`)
// 			if match := reServo.FindStringSubmatch(line); match != nil {
// 				m[usbHub]["servo_serial"] = match[1]
// 				if strings.Contains(line,c.servoSerial) {
// 					relatedUsbHub = usbHub
// 				}
// 				fmt.Println(match[1])
// 			} else if match = reGSC.FindStringSubmatch(line); match != nil {
// 				m[usbHub]["gsc_serial_dev"] = ttyUSB
// 			}
//         }
// 	}
// 	// for k, v := range m {
// 	// 	fmt.Printf("key[%s] servo_serial: %s, gsc_serial_dev: %s\n", k, v["servo_serial"], v["gsc_serial_dev"])
// 	// }
// 	if gsc_serial_dev, ok := m[relatedUsbHub]["gsc_serial_dev"]; ok {
// 		return gsc_serial_dev, nil
// 	} else {
// 		return "", errors.New("Servo/GSC serial does not match")
// 	}
// }

// func (c *CcdOpenDUT) prepareCCD(
// 	ctx context.Context,
// 	executor executor.IExecCommander,
// ) error {
// 	var err error
// 	c.goexpectSession, _, err = expect.Spawn("docker attach " + c.containerName, -1)
// 	if err != nil {
// 		return errors.Annotate(err, "spawn expect session").Err()
// 	}
// 	defer c.goexpectSession.Close()

// 	port, err := c.getSerialDevice(ctx, executor)
// 	if err != nil {
// 		return errors.Annotate(err, "get serial device").Err()
// 	}
// 	if err := c.prepareTerminal(port); err != nil {
// 		return errors.Annotate(err, "prepare terminal").Err()
// 	}
// 	ccdOpened, err := c.checkIfCcdOpened()
// 	if err != nil {
// 		return errors.Annotate(err, "check if ccd opened").Err()
// 	}
// 	if !ccdOpened {
// 		fmt.Println(c.useRmaAuth)
// 		if c.useRmaAuth {
// 			if err := c.getRmaAuthChallenge(); err != nil {
// 				return errors.Annotate(err, "get rma_auth challenge").Err()
// 			}
// 			unlockCode, err := c.provideUnlockCode()
// 			if err != nil {
// 				return errors.Annotate(err, "check if ccd opened").Err()
// 			}
// 			ccdOpened, err = c.openCcdWithRmaAuth(unlockCode)
// 			if err != nil {
// 				return errors.Annotate(err, "run rma_auth").Err()
// 			}
// 		} else {
// 			ccdOpened, err = c.runCcdopen()
// 			if err != nil {
// 				return errors.Annotate(err, "run ccd open").Err()
// 			}
// 		}
// 	} else {
// 		testlabEnabled, err := c.checkTestlabEnabled()
// 		if err != nil {
// 			return errors.Annotate(err, "check if ccd opened").Err()
// 		}
// 		if !testlabEnabled {
// 			c.testlabEnable()
// 		}
// 	}
// 	return nil
// }

// func (c *CcdOpenDUT) prepareTerminal(port string) error {
//     _, _, err := c.goexpectSession.Expect(regexp.MustCompile(`/ # `), timeout)
// 	if err != nil {
// 		return errors.Annotate(err, "waiting for sh prompt").Err()
// 	}

// 	c.goexpectSession.Send("picocom " + port + "\n")
// 	re := regexp.MustCompile(`Terminal ready`)
// 	for i := 0; i < 3; i++ {
// 		_, _, err = c.goexpectSession.Expect(re, 1 * time.Second)
// 		if err == nil {
// 			break
// 		}
// 	}
// 	if err != nil { // todo: check if matched
// 		return errors.Annotate(err, "waiting for terminal ready").Err()
// 	}

// 	for i := 0; i < 3; i++ {
// 		c.goexpectSession.Send("\n")
// 		_, _, err = c.goexpectSession.Expect(reCcd, 1 * time.Second)
// 		if err == nil {
// 			break
// 		}
// 	} // todo: check if matched
// 	if err != nil {
// 		return errors.Annotate(err, "waiting for gsc serial prompt").Err()
// 	}
// 	return nil
// }

// func (c *CcdOpenDUT) checkIfCcdOpened() (bool, error) {
//     c.goexpectSession.Send("ccd\n")
//     output, _, err := c.goexpectSession.Expect(reCcd,timeout)
//     if err != nil {
//         return false, errors.Annotate(err, "executing ccd command").Err()
//     }
//     reccdstate := regexp.MustCompile(`State: (\w+)`)
//     match := reccdstate.FindStringSubmatch(output)
// 	switch match[1] {
// 		case "Opened":
// 			return true, nil
// 		case "Locked":
// 			return false, nil
// 		case "Unlocked":
// 			return false, nil
// 		default:
// 			return false, errors.New("CCD state does not match")
// 	}
// }

// func (c *CcdOpenDUT) getRmaAuthChallenge() error {
// 	c.goexpectSession.Send("rma_auth\n")
// 	output, _, err := c.goexpectSession.Expect(reCcd,timeout)
// 	if err != nil {
// 		return errors.Annotate(err, "executing rma_auth command").Err()
// 	}
// 	rechallenge := regexp.MustCompile(`generated challenge:\s+([\s0-9A-Z]{40,})\s`)
// 	match := rechallenge.FindStringSubmatch(output)
// 	if match == nil {
// 		return errors.New("rma_auth challenge does not match")
// 	}
// 	// Remove all spaces from the challenge
// 	challenge := strings.ReplaceAll(match[1], " ", "")
// 	fmt.Println("Follow this link to generate unlock code:")
// 	url := "https://www.google.com/chromeos/partner/console/cr50reset?challenge=" + challenge
// 	fmt.Println(url)
// 	return nil
// }

// func (c *CcdOpenDUT) provideUnlockCode() (string,error) {
// 	var unlock_code string
// 	fmt.Print("Enter unlock code (leave empty to skip): ")
// 	fmt.Scanln(&unlock_code)
// 	// verify unlock code
// 	// fmt.Println(unlock_code)
// 	if unlock_code == "" {
// 		// skip rma
// 	}
// 	return unlock_code, nil
// }

// func (c *CcdOpenDUT) openCcdWithRmaAuth(unlock_code string) (bool, error) {
// 	c.goexpectSession.Send("rma_auth " + unlock_code + "\n")
// 	output, _, err := c.goexpectSession.Expect(reCcd,timeout)
// 	ccd_opened := false
// 	if err != nil {
// 		return ccd_opened, errors.Annotate(err, "waiting for a communicate from ccd command").Err()
// 	}
// 	if strings.Contains(string(output), "CCD Opened") {
// 		fmt.Println("CCD Opened")
// 		ccd_opened = true
// 	} else if strings.Contains(string(output), "Auth code does not match") {
// 		return ccd_opened, errors.New("Auth code does not match.")
// 	}
// 	return ccd_opened, nil
// }

// func (c *CcdOpenDUT) runCcdopen() (bool, error) {
// 	fmt.Print("You will be asked to press the physical power button multiple times. Follow the instructions.")
// 	for i := 0; i < 4; i++ {
// 		fmt.Print(".")
// 		time.Sleep(time.Second)
// 	}
// 	fmt.Print("\n")

// 	c.goexpectSession.Send("ccd open\n")
// 	ccdTimeout := 10 * time.Second
// 	ccdOpened := false
// 	// var err error
// 	reccdopen := regexp.MustCompile(`(Press the physical button now|PP press counted|Another press will be required soon|Timeout waiting for power button|CCD Opened)`)
// 	for i := 0; i < 10; i++ {
// 		output, _, err := c.goexpectSession.Expect(reccdopen,ccdTimeout)
// 		// fmt.Println(output)
// 		if strings.Contains(string(output), "CCD Opened") {
// 			fmt.Println("CCD Opened")
// 			ccdOpened = true
// 			break
// 		} else if strings.Contains(string(output), "Timeout waiting for power button") {
// 			fmt.Println("Timeout waiting for power button!")
// 			err = errors.Annotate(err, "waiting for ack for power button press").Err()
// 			// break // todo: err
// 		} else if strings.Contains(string(output), "PP press counted!") {
// 			fmt.Println("PP press counted")
// 		} else if strings.Contains(string(output), "Press the physical button now!") {
// 			fmt.Println("Press the physical button now!")
// 			ccdTimeout = 10 * time.Second
// 		} else if strings.Contains(string(output), "Another press will be required soon.") {
// 			fmt.Println("Another press will be required soon.")
// 			ccdTimeout = 120 * time.Second
// 		}

// 		if err != nil {
// 			return ccdOpened, errors.Annotate(err, "waiting for a communicate from ccd command").Err()
// 		}
// 	}
// 	return ccdOpened, nil
// }

// func (c *CcdOpenDUT) checkTestlabEnabled() (bool, error) {
// 	c.goexpectSession.Send("ccd testlab\n")
// 	output, _, err := c.goexpectSession.Expect(reCcd,timeout)
// 	if err != nil {
// 		return false, errors.Annotate(err, "executing ccd testlab command").Err()
// 	}

// 	reccd := regexp.MustCompile(`CCD test lab mode\s(\w+)`)
// 	match := reccd.FindStringSubmatch(output)
// 	// todo: error
// 	switch match[1] {
// 		case "enabled":
// 			// fmt.Println(match[0])
// 			return true, nil
// 		case "disabled":
// 			return false, nil
// 		default:
// 			return false, errors.New("CCD testlab mode does not match")
// 	}
// }

// func (c *CcdOpenDUT) testlabEnable() error {

// 	c.goexpectSession.Send("ccd testlab enable\n")
// 	retestlab := regexp.MustCompile(`(Press the physical button now|PP press counted|Updating testlab to true|CCD test lab mode enabled)`)
// 	for true {
// 		output, _, err := c.goexpectSession.Expect(retestlab,3000 * time.Millisecond)
// 		if strings.Contains(string(output), "Updating testlab to true") || strings.Contains(string(output), "CCD test lab mode enabled"){
// 				fmt.Println("Updating testlab to true")
// 				break
// 			} else if strings.Contains(string(output), "PP press counted!") {
// 				fmt.Println("PP press counted")
// 			} else if strings.Contains(string(output), "Press the physical button now!") {
// 				fmt.Println("Press the physical button now!")
// 			}
// 		if err != nil {
// 			return errors.Annotate(err, "enabling ccd testlab mode").Err()
// 		}
// 	}
// 	return nil
// }
