// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var allowedCmdPaths = map[string]bool{
	"/usr/bin/puppet agent -t --color=false --onetime --no-daemonize":            true,
	"/usr/local/bin/puppet agent -t --color=false --onetime --no-daemonize":      true,
	"/opt/puppetlabs/bin/puppet agent -t --color=false --onetime --no-daemonize": true,
}

var execFlag = flag.String("exec", "", "Execute supported command")
var logPathFlag = flag.String("logpath", "/var/log", "Specify log file path")

func RunCmd(cmdStr string) (stdout string, stderr string, exitCode int) {
	exitCode = 0
	splitCmd := strings.Fields(cmdStr)
	var outb, errb bytes.Buffer
	cmd := exec.Command(cmdStr)
	if len(splitCmd) > 1 {
		cmd := exec.Command(splitCmd[0], splitCmd[1:]...)
		cmd.Stdout = &outb
		cmd.Stderr = &errb
		err := cmd.Run()
		if exiterr, ok := err.(*exec.ExitError); ok {
			exitCode = exiterr.ExitCode()
		} else {
			log.Fatal(err)
		}
		return outb.String(), errb.String(), exitCode
	}
	cmd.Stdout = &outb
	cmd.Stderr = &errb
	err := cmd.Run()
	if exiterr, ok := err.(*exec.ExitError); ok {
		exitCode = exiterr.ExitCode()
	}
	return outb.String(), errb.String(), exitCode
}

func main() {
	flag.Parse()

	if *execFlag == "" {
		log.Printf("exec flag must be a single string matching one of:\n\n%s", *execFlag)
		os.Exit(1)
	}
	if !allowedCmdPaths[*execFlag] {
		var keys string
		for k := range allowedCmdPaths {
			keys += fmt.Sprintf("%s\n", k)
		}
		log.Fatalf("Unsupported cmd: '%s'.\nexec flag must be a single string matching one of:\n\n%s", *execFlag, keys)
	}

	if _, err := os.Stat(*logPathFlag); os.IsNotExist(err) {
		log.Printf("Log path: '%s' does not exist.", *logPathFlag)
		os.Exit(1)
	}
	logFile := filepath.Join(*logPathFlag, "run_puppet.log")
	f, err := os.OpenFile(logFile, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer f.Close()

	log.SetOutput(f)
	stdout, stderr, exitCode := RunCmd(*execFlag)
	log.Printf("-----------------------------------------------")
	log.Printf("stdout: '%s'", stdout)
	log.Printf("stderr: '%s'", stderr)
	log.Printf("exit code: %d", exitCode)
}
