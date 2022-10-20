// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"bytes"
	"flag"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var SupportedCmds = [...]string{
	"/usr/local/bin/run_puppet.sh",
	"/usr/bin/puppet",
	"/usr/local/bin/puppet",
	"/opt/puppetlabs/bin/puppet",
}

var ExecFlag = flag.String("exec", "", "Execute supported command")
var LogPathFlag = flag.String("logpath", "/var/log", "Specify log file path")

func RunCmd(cmdStr string) (stdout string, stderr string, exitCode int) {
	splitCmd := strings.Fields(cmdStr)
	var outb, errb bytes.Buffer
	cmd := exec.Command(cmdStr)
	if len(splitCmd) > 1 {
		cmd := exec.Command(splitCmd[0], splitCmd[1:]...)
		cmd.Stdout = &outb
		cmd.Stderr = &errb
		err := cmd.Run()
		exitError, _ := err.(*exec.ExitError)
		return outb.String(), errb.String(), exitError.ExitCode()
	}
	cmd.Stdout = &outb
	cmd.Stderr = &errb
	err := cmd.Run()
	exitError, _ := err.(*exec.ExitError)
	return outb.String(), errb.String(), exitError.ExitCode()
}

func main() {
	flag.Parse()

	if *ExecFlag == "" {
		log.Printf("exec flag must be a single string matching one of:\n\n%s", *ExecFlag)
		os.Exit(1)
	}

	pass := false
	for _, cmd := range SupportedCmds {
		if cmd == *ExecFlag {
			pass = true
			break
		}
	}
	if pass == false {
		msg := strings.Join(SupportedCmds[:], "\n")
		log.Printf("Unsupported cmd: '%s'.\nexec flag must be a single string matching one of:\n\n%s", *ExecFlag, msg)
		os.Exit(1)
	}
	if _, err := os.Stat(*LogPathFlag); os.IsNotExist(err) {
		log.Printf("Log path: '%s' does not exist.", *LogPathFlag)
		os.Exit(1)
	}
	logFile := filepath.Join(*LogPathFlag, "cbl_launcher.log")
	f, err := os.OpenFile(logFile, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer f.Close()

	log.SetOutput(f)
	stdout, stderr, exitCode := RunCmd(*ExecFlag)
	log.Printf("-----------------------------------------------")
	log.Printf("stdout: '%s'", stdout)
	log.Printf("stderr: '%s'", stderr)
	log.Printf("exit code: %d", exitCode)
}
