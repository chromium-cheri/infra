// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"infra/cros/cmd/common_lib/common"
	"log"
	"os/exec"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
)

const host = "satlab-0wgtfqin1850812d-host1"

func main() {

	// connectDocker()

	run("connect", host)
	run("devices")
	run("root")
	run("connect", host)
	run("devices")
	run("shell", "pgrep", "update_engine")
	run("shell", "getprop", "ro.system.build.version.incremental")
	run("shell", "setenforce", "0")
	// run("shell", "exit 0")
	// run("shell", "exit 1")
	// run("shell", "exit 2")
	// run("shell", "exit 3")
	run("shell", "ls")
	run("shell", "ls; echo $?")
	run("shell", "exit 4; echo $?")
	run("shell", "exit 127")
	run("shell", "exit 227")
}

func connectDocker() {
	ctx := context.Background()

	serverAddress := "192.168.11.2:80"
	conn, err := common.ConnectWithService(ctx, serverAddress)
	if err != nil {
		panic(err)
	}
	// Construct CTR client
	c := api.NewADBServiceClient(conn)
	if c == nil {
		panic("client is empty")
	}
	res, err := c.ExecCommand(ctx, &api.ADBCommandRequest{
		Command: "devices",
	})
	if err != nil {
		panic(err)
	}
	log.Printf(string(res.GetStdout()[:]))
}

func run(command string, args ...string) {
	fullCommand := fmt.Sprintf("adb %s %s", command, strings.Join(args, " "))
	fmt.Println("======================================")
	fmt.Println("Running command", fullCommand)
	var a []string
	a = append(a, command)
	a = append(a, args...)
	var exitCode int32
	fmt.Println("======================================")
	o, e, err := RunComman("adb", a...)
	fmt.Println("--STDERR:", e)
	if err != nil {
		exitCode = 1
		e = err.Error()
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = int32(exitErr.ExitCode())
			fmt.Printf("Exit Status: %d\n", exitErr.ExitCode())
			e = exitErr.Error()
		}
	}
	fmt.Println("STDOUT:", o)
	fmt.Println("STDERR:", e)
	fmt.Println("EXIT code:", exitCode)
}

func RunComman(command string, args ...string) (stdout string, stderr string, err error) {
	cmd := exec.Command(command, args...)
	cmd.Stdin = strings.NewReader("some input")
	var outB strings.Builder
	var errB strings.Builder
	cmd.Stdout = &outB
	cmd.Stderr = &errB
	err = cmd.Run()
	return outB.String(), errB.String(), err
}
