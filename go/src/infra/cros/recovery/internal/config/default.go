// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// Default config for recovery instances.
// Please change careful to avoid breakage.
const defaultPlans = `
{
    "repair_dut": {
      "verifiers": [
        "dut_rpm_info",
        "dut_ping",
        "dut_ssh",
        "servo_host_servod_stop"
      ],
      "actions": {
        "dut_rpm_info": {
          "allow_fail": true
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
        "servo_host_ping",
        "servo_host_ssh",
        "servod_lidopen"
      ],
      "actions": {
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
