// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package recovery

const wifiRouterRepairPlanBody = `
"critical_actions": [
	"wifirouter_state_broken",
	"cros_ping",
	"cros_ssh",
	"cros_is_on_stable_version",
	"is_wifirouter_tools_present",
	"wifirouter_state_working"
],
"actions": {
	"is_wifirouter_tools_present":{
		"docs": [
			"check whether wifirouter critial tools present: ",
			"tcpdump, hostapd, dnsmasq, netperf, iperf"
		],
		"dependencies": [
			"cros_ssh"
		],
		"exec_name":"cros_is_tool_present",
		"exec_extra_args": [
			"tools:tcpdump,hostapd,dnsmasq,netperf,iperf"
		]
	},
	"cros_is_on_stable_version" : {
		"docs":[
			"check whether wifirouter os version is same as stableversion"
		],
		"dependencies":[
			"has_wifirouter_stable_version"
		],
		"exec_extra_args": [
			"os_name:gale-test-ap-tryjob/R92-13982.81.0-b4959409"
		],
		"recovery_actions":[
			"install_wifirouter_stable_os"
		]


	},
	"install_wifirouter_stable_os":{
		"docs": [
			"Install wifirouter stable os. Currently only has one version"
		],
		"conditions": [
			"has_wifirouter_stable_version"
		],
		"exec_name": "cros_provision",
		"exec_extra_args":[
			"os_name:gale-test-ap-tryjob/R92-13982.81.0-b4959409"
		],
		"exec_timeout":{
			"seconds": 3600
		}
	}


}
`
