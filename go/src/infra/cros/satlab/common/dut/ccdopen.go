// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"fmt"
    "log"
	"os/exec"
	"regexp"
	"strings"
    "time"

	"github.com/google/goexpect"

	"go.chromium.org/luci/common/errors"

	"infra/cros/satlab/common/paths"
	"infra/cros/satlab/common/utils/executor"
)

const (
    timeout = 5 * time.Second
    bufferSize = 8192
)

// CcdOpenDUT contains fields necessary to open DUT's CCD
type CcdOpenDUT struct {
	// Serial number of the servo.
	servoSerial string
}

func (c *CcdOpenDUT) startDockerContainerForGscSerial(
	ctx context.Context,
	executor executor.IExecCommander,
) error {

	args := []string{
		paths.DockerPath,
		"kill",
		c.containerName,
	}
	executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))


	args = []string{
		paths.DockerPath,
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

	out, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	if err != nil {
		return errors.Annotate(err, "start docker container for gsc serial").Err()
	}
	return nil
}

func (c *CcdOpenDUT) getSerialDevicesById(
	ctx context.Context,
	executor executor.IExecCommander,
) string, error {
	args = []string{
		paths.DockerPath,
		"exec",
		c.containerName,
		"ls",
		"/dev/serial/by-id/",
	}
	out, err = executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	if err != nil {
		return "", errors.Annotate(err, "get serial devices by id").Err()
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func (c *CcdOpenDUT) getRelatedUsbHub(
	ctx context.Context,
	executor executor.IExecCommander,
) string, error {
	var relatedUsbHub string
	m := make(map[string]map[string]string)
	for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if strings.Contains(line, "-if00-") {
            fmt.Println(line)
			args := []string{
				paths.DockerPath,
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
			var symlink = strings.TrimRight(string(out), "\n\t")
			fmt.Println(symlink)

			args = []string{
				paths.DockerPath,
				"exec",
				c.containerName,
				"udevadm",
				"info",
				"-q",
				"path",
				"-n",
				symlink,
			}
			out, err = executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
			if err != nil {
				return "", errors.Annotate(err, "udevadm").Err()
			}
			outp := strings.TrimRight(string(out), "\n\t")
			// fmt.Println(outp)
			var re2 = regexp.MustCompile(`usb\d+/(\d+-\d+)/`)
			match := re2.FindStringSubmatch(outp)
			usbHub := match[1] // if length(range) > 0
			fmt.Println(usbHub)
			
			if m[usbHub] == nil {
				m[usbHub] = make(map[string]string)
			}
			var re1 = regexp.MustCompile(`(SERVO.+)-if00-.+`)
			var regsc = regexp.MustCompile(`Cr50|Ti50`)
			if match := re1.FindStringSubmatch(line); match != nil {
				m[usbHub]["servo_serial"] = match[1]
				if strings.Contains(line,c.servoSerial) {
					relatedUsbHub = usbHub
				}
				fmt.Println(match[1])
			} else if match = regsc.FindStringSubmatch(line); match != nil {
				m[usbHub]["gsc_serial_dev"] = symlink
			}
        }
	}
	for k, v := range m {
		fmt.Printf("key[%s] servo_serial: %s, gsc_serial_dev: %s\n", k, v["servo_serial"], v["gsc_serial_dev"])
	}
	//check if two elements

    // execute(m[relatedUsbHub]["gsc_serial_dev"])
	return m[relatedUsbHub]["gsc_serial_dev"], nil
}

func (c *CcdOpenDUT) prepareCCD(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	c.expectSession, _, err := expect.Spawn(fmt.Sprintf("docker attach " + c.containerName), -1)
	if err != nil {
		log.Fatal(err)
	}
	defer c.expectSession.Close()
	prepareTerminal()
}

func (c *CcdOpenDUT) prepareTerminal(
	ctx context.Context,
	executor executor.IExecCommander,
) error {

	// fmt.Println("sh prompt")
    _, _, err = c.expectSession.Expect(regexp.MustCompile(`/ # `), timeout)
	// if err == nil {
	// 	fmt.Println("sh prompt matched")
	// }
	if err != nil {
		log.Fatal(errors.Annotate(err, "waiting for sh prompt").Err())
	}

	// fmt.Println("terminal prompt")
	c.expectSession.Send("picocom " + port + "\n")
	re := regexp.MustCompile(`Terminal ready`)
	for i := 0; i < 3; i++ {
		_, _, err = c.expectSession.Expect(re, 1 * time.Second)
		if err == nil {
			// fmt.Println("Terminal ready prompt matched")
			break
		}
	}
	if err != nil {
		log.Fatal(errors.Annotate(err, "waiting for terminal ready").Err())
	}

	for i := 0; i < 3; i++ {
		c.expectSession.Send("\n")
		re = regexp.MustCompile(`>\s`)
		_, _, err = c.expectSession.Expect(re, 1 * time.Second)
		if err == nil {
			// fmt.Println("> prompt matched")
			break
		}
	}
	if err != nil {
		log.Fatal(errors.Annotate(err, "waiting for gsc serial prompt").Err())
	}
	return nil
}

func (c *CcdOpenDUT) checkIfCcdOpened(
	ctx context.Context,
	executor executor.IExecCommander,
) bool, error {
	var ccd_opened bool = false
    c.expectSession.Send("ccd\n")
    output, _, err := c.expectSession.Expect(re,timeout)
    if err != nil {
        log.Fatal(err)
    }

    reccdstate := regexp.MustCompile(`State: (\w+)`)
    match := reccdstate.FindStringSubmatch(output)
    // fmt.Println(match[0])
    if match[1] == "Opened" { // switch case
        ccd_opened = true
    } else if match[1] == "Locked" || match[1] == "Unlocked" {
        // continue
    } else {
		log.Fatal(errors.Annotate(err, "checking ccd state").Err())
    }
	return ccd_opened, nil
}

func (c *CcdOpenDUT) getChallenge(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	
}

func (c *CcdOpenDUT) provideUnlockCode(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	
}

func (c *CcdOpenDUT) runRmaAuth(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	
}

func (c *CcdOpenDUT) testlabStatusCheck(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	
}

func (c *CcdOpenDUT) testlabEnable(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	
}


// TriggerRun 
func (c *CcdOpenDUT) TriggerRun(
	ctx context.Context,
	executor executor.IExecCommander,
) error {
	// startDockerContainerForGscSerial
	// getSerialDevicesById
	// getRelatedUsbHubByServoSerial
	// execute: add -rmaauth bool or -getchallenge -unlockkey=
	//   prepareTerminal
	//   checkCcdState
	//   rma_auth/ccdopen: getChallenge -> provideUnlockCode -> rmaAuth(UnlockCode)
	//   testlabStatusCheck
	//   testlabEnable
	fmt.Println("common/dut/ccdopen.go: TriggerRun" + c.servoSerial)
	
	c.containerName := "serial-" + c.servoSerial

	// args = []string{
	// 	paths.DockerPath,
	// 	"exec",
	// 	c.containerName,
	// 	"ls",
	// 	"/dev/serial/by-id/",
	// }
	// out, err = executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	// if err != nil {
	// 	return errors.Annotate(err, "get serial devices by id").Err()
	// }

	// var relatedUsbHub string
	// m := make(map[string]map[string]string)
	// for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
	// 	if strings.Contains(line, "-if00-") {
    //         fmt.Println(line)
	// 		args := []string{
	// 			paths.DockerPath,
	// 			"exec",
	// 			c.containerName,
	// 			"readlink",
	// 			"-f",
	// 			"/dev/serial/by-id/" + line,
	// 		}
	// 		out, err := executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	// 		if err != nil {
	// 			return errors.Annotate(err, "readlink").Err()
	// 		}
	// 		var symlink = strings.TrimRight(string(out), "\n\t")
	// 		fmt.Println(symlink)

	// 		args = []string{
	// 			paths.DockerPath,
	// 			"exec",
	// 			c.containerName,
	// 			"udevadm",
	// 			"info",
	// 			"-q",
	// 			"path",
	// 			"-n",
	// 			symlink,
	// 		}
	// 		out, err = executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	// 		if err != nil {
	// 			return errors.Annotate(err, "udevadm").Err()
	// 		}
	// 		outp := strings.TrimRight(string(out), "\n\t")
	// 		// fmt.Println(outp)
	// 		var re2 = regexp.MustCompile(`usb\d+/(\d+-\d+)/`)
	// 		match := re2.FindStringSubmatch(outp)
	// 		usbHub := match[1] // if length(range) > 0
	// 		fmt.Println(usbHub)
			
	// 		if m[usbHub] == nil {
	// 			m[usbHub] = make(map[string]string)
	// 		}
	// 		var re1 = regexp.MustCompile(`(SERVO.+)-if00-.+`)
	// 		var regsc = regexp.MustCompile(`Cr50|Ti50`)
	// 		if match := re1.FindStringSubmatch(line); match != nil {
	// 			m[usbHub]["servo_serial"] = match[1]
	// 			if strings.Contains(line,c.servoSerial) {
	// 				relatedUsbHub = usbHub
	// 			}
	// 			fmt.Println(match[1])
	// 		} else if match = regsc.FindStringSubmatch(line); match != nil {
	// 			m[usbHub]["gsc_serial_dev"] = symlink
	// 		}
    //     }
	// }
	// for k, v := range m {
	// 	fmt.Printf("key[%s] servo_serial: %s, gsc_serial_dev: %s\n", k, v["servo_serial"], v["gsc_serial_dev"])
	// }
	// //check if two elements

    // execute(m[relatedUsbHub]["gsc_serial_dev"])


	// defer
	args = []string{
		paths.DockerPath,
		"kill",
		c.containerName,
	}
	out, err = executor.CombinedOutput(exec.CommandContext(ctx, args[0], args[1:]...))
	if err != nil {
		return errors.Annotate(err, "kill serial").Err()
	}

	return nil
}


func execute(port string) {

    var ccd_opened bool = false

    // Create a new Expect instance.
    // docker run (os)
    // docker exec serial check (os)
    // docker exec picocom (expect)
    // no arguments ok if only one servo connected
	e, _, err := expect.Spawn(fmt.Sprintf("docker attach " + c.containerName), -1)
	// e, _, err := expect.Spawn(fmt.Sprintf("docker exec -it picocom " + port), -1)
	if err != nil {
		log.Fatal(err)
	}
	defer e.Close()

	// fmt.Println("sh prompt")
    _, _, err = e.Expect(regexp.MustCompile(`/ # `), timeout)
	// if err == nil {
	// 	fmt.Println("sh prompt matched")
	// }
	if err != nil {
		log.Fatal(errors.Annotate(err, "waiting for sh prompt").Err())
	}

	// re1 := regexp.MustCompile(`(.+)`)
    // _, matched, err := e.Expect(re1, timeout)
	// if err == nil {
	// 	fmt.Println("picocom prompt matched")
	// 	fmt.Println(matched[1])
	// }
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println("terminal prompt")
	e.Send("picocom " + port + "\n")
	re := regexp.MustCompile(`Terminal ready`)
	for i := 0; i < 3; i++ {
		_, _, err = e.Expect(re, 1 * time.Second)
		if err == nil {
			// fmt.Println("Terminal ready prompt matched")
			break
		}
	}
	if err != nil {
		log.Fatal(errors.Annotate(err, "waiting for terminal ready").Err())
	}

	for i := 0; i < 3; i++ {
		e.Send("\n")
		re = regexp.MustCompile(`>\s`)
		_, _, err = e.Expect(re, 1 * time.Second)
		if err == nil {
			// fmt.Println("> prompt matched")
			break
		}
	}
	if err != nil {
		log.Fatal(errors.Annotate(err, "waiting for gsc serial prompt").Err())
	}

    e.Send("ccd\n")
    output, _, err := e.Expect(re,timeout)
    if err != nil {
        log.Fatal(err)
    }

    reccdstate := regexp.MustCompile(`State: (\w+)`)
    match := reccdstate.FindStringSubmatch(output)
    // fmt.Println(match[0])
    if match[1] == "Opened" { // switch case
        ccd_opened = true
    } else if match[1] == "Locked" || match[1] == "Unlocked" {
        // continue
    } else {
		log.Fatal(errors.Annotate(err, "checking ccd state").Err())

    }

    if !ccd_opened {
        // var q string
        // fmt.Print("Enter unlock code: ")
        // fmt.Scanln(&q)

        e.Send("rma_auth\n")
    
        output, _, err = e.Expect(re,timeout)
        if err != nil {
            log.Fatal(err)
        }
        rechallenge := regexp.MustCompile(`generated challenge:\s+([\s0-9A-Z]{40,})\s`)
		// rechallenge := regexp.MustCompile(`>\s`)
        match = rechallenge.FindStringSubmatch(output)
        challenge := strings.ReplaceAll(match[1], " ", "")
        // challenge := strings.ReplaceAll(match[1], regexp.MustCompile(`\s`), "")
        // todo: remove spaces from the challenge
        // fmt.Println(output)
        // fmt.Println(match[0])
        url := "https://www.google.com/chromeos/partner/console/cr50reset?challenge=" + challenge // todo: add + "&hwid=%s"
        fmt.Println(url)
    
        var unlock_code string
        fmt.Print("Enter unlock code (leave empty to skip): ")
        fmt.Scanln(&unlock_code)
        // verify unlock code
        // fmt.Println(unlock_code)
        if unlock_code == "" {
            // skip rma
        }
    
        e.Send("rma_auth " + unlock_code + "\n")
        output, _, err = e.Expect(re,timeout)
        if err != nil {
            log.Fatal(err)
        }
        fmt.Println(output)
        if strings.Contains(string(output), "CCD Opened") {
            fmt.Println("CCD Opened")
            ccd_opened = true
        } else if strings.Contains(string(output), "Auth code does not match") {
            fmt.Println("Wrong unlock code.")
        }
    }

    if !ccd_opened {
        fmt.Print("You will be asked to press the physical power button multiple times. Follow the instructions.")
        for i := 0; i < 4; i++ {
            fmt.Print(".")
            time.Sleep(time.Second)
        }
        fmt.Print("\n")

        e.Send("ccd open\n")
        ccdtimeout := 10 * time.Second
        reccdopen := regexp.MustCompile(`(Press the physical button now|PP press counted|Another press will be required soon|Timeout waiting for power button|CCD Opened)`)
        for true {
            output, _, err := e.Expect(reccdopen,ccdtimeout)
			fmt.Println(output)
            if strings.Contains(string(output), "CCD Opened") {
				fmt.Println("CCD Opened")
				break
			} else if strings.Contains(string(output), "Timeout waiting for power button") {
				fmt.Println("Timeout waiting for power button!")
				log.Fatal(errors.Annotate(err, "waiting for ack for power button press").Err())
				// break // todo: err
			} else if strings.Contains(string(output), "PP press counted!") {
				fmt.Println("PP press counted")
			} else if strings.Contains(string(output), "Press the physical button now!") {
				fmt.Println("Press the physical button now!")
				ccdtimeout = 10 * time.Second
			} else if strings.Contains(string(output), "Another press will be required soon.") {
				fmt.Println("Another press will be required soon.")
				ccdtimeout = 120 * time.Second
			}
            if err != nil {
				// fmt.Println(output)
                log.Fatal(errors.Annotate(err, "waiting for a communicate from ccd command").Err())
            }
        }
    }
    if ccd_opened {
        e.Send("ccd testlab\n")

        output, _, err = e.Expect(re,timeout)
        if err != nil {
            log.Fatal(err)
        }
        // fmt.Println(string(output))

        reccd := regexp.MustCompile(`CCD test lab mode\s(\w+)`)
        match = reccd.FindStringSubmatch(output)
        // fmt.Println(match[0])
        // if match[1] == "enabled" {
        //     fmt.Println(match[0])
        //     return
        // } else if match[1] == "disabled" {
        //     // continue
        // } else {
		// 	log.Fatal(log.Fatal(errors.Annotate(err, "checking ccd testlab mode").Err()))
        // }
		switch match[1] {
			case "enabled":
				fmt.Println(match[0])
				return
			case "disabled":
				// do nothing
			default:
				log.Fatal(errors.Annotate(err, "checking ccd testlab mode").Err())
		}

        e.Send("ccd testlab enable\n")
        retestlab := regexp.MustCompile(`(Press the physical button now|PP press counted|Updating testlab to true|CCD test lab mode enabled)`)
        for true {
            output, _, err := e.Expect(retestlab,3000 * time.Millisecond)
            if strings.Contains(string(output), "Updating testlab to true") || strings.Contains(string(output), "CCD test lab mode enabled"){
                    fmt.Println("Updating testlab to true")
                    break
                } else if strings.Contains(string(output), "PP press counted!") {
                    fmt.Println("PP press counted")
                } else if strings.Contains(string(output), "Press the physical button now!") {
                    fmt.Println("Press the physical button now!")
                }
            if err != nil {
                log.Fatal(errors.Annotate(err, "enabling ccd testlab mode").Err())
            }
        }
    } else {
        log.Fatal(errors.Annotate(err, "ccd open").Err())
    }
}
