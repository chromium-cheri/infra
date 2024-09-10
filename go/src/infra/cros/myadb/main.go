// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"os/exec"
	"strings"
)

const host = "satlab-0wgtfqin18508127-al13"

func main() {

	run("connect", host)
	run("devices")
	run("root")
	run("connect", host)
	run("devices")
	run("shell", "pgrep", "update_engine")
	run("shell", "getprop", "ro.system.build.version.incremental")
	run("shell", "setenforce", "0")
	run("shell", "getenforce")
}

func run(command string, args ...string) {
	fullCommand := fmt.Sprintf("adb %s %s", command, strings.Join(args, " "))
	fmt.Println("======================================")
	fmt.Println("Running command", fullCommand)
	var a []string
	a = append(a, command)
	a = append(a, args...)
	fmt.Println("======================================")
	o, e, err := RunComman("adb", a...)
	if err != nil {
		panic(err)
	}
	fmt.Println("STDOUT:", o)
	fmt.Println("STDERR:", e)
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
