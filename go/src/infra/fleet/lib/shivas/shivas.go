// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package shivas

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

var (
	shivas    = "/usr/local/bin/shivas"
	Namespace = "BROWSER"
	dev       = false
)

// Run shivas, get json
func RunShivas(action string, thing string, args []string, things []string) ([]byte, error) {
	/*
		Args:
			action: add update delete get rename replace
			args: additional shivas arguments, eg:
			thing: machine host kvm rpm switch drac nic vm rack platform vlan
			things: list of names
		Returns:
			json byte array and error
	*/
	var params []string
	var cmd []string
	err := os.Setenv("SHIVAS_NO_PROMPT", "true")
	if err != nil {
		return nil, err
	}
	err = os.Unsetenv("SHIVAS_NO_JSON_EMIT")
	if err != nil {
		return nil, err
	}

	params = append(args, things...)
	if dev {
		cmd = append([]string{action, thing, "-dev", "-namespace", Namespace, "-json"}, params...)
	} else {
		cmd = append([]string{action, thing, "-namespace", Namespace, "-json"}, params...)
	}
	fmt.Printf("%s %s\n", shivas, cmd)
	cmd_handle := exec.Command(shivas, cmd...)
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cmd_handle.Stdout = stdout
	cmd_handle.Stderr = stderr
	err = cmd_handle.Run()
	stderr_str := string(stderr.Bytes())
	if len(stderr_str) > 0 {
		// err_str := string(stderr)
		if strings.Contains(stderr_str, "interactive login is required") {
			log.Fatal("No shivas credentials. Run `shivas login`")
		}
		log.Printf(string(stderr_str))
	}
	return stdout.Bytes(), err
}

func GetHosts(hosts []string, args []string) (HostData, error) {
	host_json, err := RunShivas("get", "host", args, hosts)
	var hostData HostData
	json.Unmarshal(host_json, &hostData)
	return hostData, err
}

func GetMachines(machines []string, args []string) (MachineData, error) {
	machine_json, err := RunShivas("get", "machine", args, machines)
	var machineData MachineData
	json.Unmarshal(machine_json, &machineData)
	return machineData, err
}

func GetVlans(vlans []string, args []string) (VlanData, error) {
	vlan_json, err := RunShivas("get", "vlan", args, vlans)
	var vlanData VlanData
	json.Unmarshal(vlan_json, &vlanData)
	return vlanData, err
}

func GetKvms(kvms []string, args []string) (KvmData, error) {
	kvm_json, err := RunShivas("get", "kvm", args, kvms)
	var kvmData KvmData
	json.Unmarshal(kvm_json, &kvmData)
	return kvmData, err
}
