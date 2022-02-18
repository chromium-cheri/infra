// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package recovery

// galeOsName is used as stable version for gale.
// It is used until stableversion tool for ap/pcap is ready
// b:216192539
const galeOsName = "gale-test-ap-tryjob/R92-13982.81.0-b4959409"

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
			"TODO: this is intermittent solution for wifirouter",
			" .     when new stable version tool is ready ",
			"check whether wifirouter os version is same as stableversion"
		],
		"dependencies":[
			"has_wifirouter_stable_version"
		],
		"exec_extra_args": [
			"os_name:` + galeOsName + `"
		],
		"recovery_actions":[
			"install_wifirouter_stable_os"
		]


	},
	"has_wifirouter_stable_version" :{
		"docs": [
			"TODO: hardcoded to only accept model=gale, board=gale routers."
			"Need to update when stable version is ready"
		],
		"exec_name": "is_wifirouter_board_model_matching",
		"exec_extra_args": [
			"board-model-list:gale-gale"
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
			"os_name:` + galeOsName + `"
		],
		"exec_timeout":{
			"seconds": 3600
		}
	}
}
`
