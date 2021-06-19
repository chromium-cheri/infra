// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// Note: This plan created only as example and will be replaced by correct one by further CL.

// Default config for recovery instances.
// Please change careful to avoid breakage.
const defaultPlans = `
{
    "repair_dut": {
      "verifiers": [
        "dut_rpm_info",
        "dut_rpm_info",
        "dut_ping",
        "dut_ping",
        "dut_ssh",
        "servo_host_servod_stop"
      ],
      "actions": {
        "dut_rpm_info": {
          "allow_fail": true
        },
        "dut_ping":{
          "cache_strategy":"never"
        },
        "dut_ssh": {
          "dependencies": [
            "dut_ping"
          ]
        },
        "servo_host_servod_stop": {
          "allow_fail": true
        }
      }
    },
    "repair_servo": {
      "verifiers": [
        "deep_dependencies_action",
        "servo_host_ping",
        "servo_host_ssh",
        "servod_lidopen"
      ],
      "actions": {
        "always_good":{
          "exec_name":"sample_pass",
          "dependencies": [
            "always_good2",
            "servo_host_fail",
            "sample_pass",
            "always_good2",
            "sample_pass",
            "always_good2",
            "sample_pass",
            "always_good2",
            "sample_pass",
            "always_good2",
            "sample_pass",
            "always_good2",
            "sample_pass"
          ]
        },
        "always_good2":{
          "exec_name":"sample_pass",
          "cache_strategy":"NEVER"
        },
        "deep_dependencies_action":{
          "dependencies": [
            "always_good",
            "always_good2"
          ]
        },
        "servo_host_ssh": {
          "dependencies": [
            "servo_host_ping"
          ]
        },
        "servod_lidopen": {
          "exec_name":"sample_fail",
          "dependencies": [
            "servod_echo"
          ],
          "recoveries": [
            "servod_lidopen_recover",
            "sample_pass"
          ],
          "allow_fail": true
        },
        "servod_lidopen_recover":{
          "dependencies": [
            "servod_echo"
          ]
        },
        "servo_host_servod_init": {
          "dependencies":[
            "servo_host_ssh"
          ]
        },
        "servod_echo": {
          "dependencies":[
            "servo_host_servod_init"
          ]
        }
      },
      "allow_fail": true
    },
    "repair_labstation": {
      "verifiers": [
        "dut_rpm_info",
        "dut_ping",
        "dut_ssh"
      ],
      "actions": {
        "dut_rpm_info": {
          "allow_fail": true
        },
        "dut_ssh": {
          "dependencies": [
            "dut_ping",
            "sample_pass"
          ]
        }
      }
    }
}
`
