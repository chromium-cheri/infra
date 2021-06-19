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
        "dut_rpm_info",
        "dut_ping",
        "dut_ping",
        "dut_ssh"
      ],
      "actions": {
        "dut_rpm_info": {
          "allow_fail": true
        },
        "dut_ping":{
          "cache":"never"
        },
        "dut_ssh": {
          "dependencies": [
            "dut_ping"
          ]
        }
      }
    },
    "repair_servo": {
      "verifiers": [
        "servo_host_ping",
        "servo_host_ssh",
        "servo_host_fail"
      ],
      "actions": {
        "servo_host_ssh": {
          "dependencies": [
            "servo_host_ping"
          ]
        },
        "servo_host_fail": {
          "exec_name":"sample_fail",
          "dependencies": [
            "servo_host_ping"
          ],
          "recoveries": [
            "sample_pass"
          ],
          "allow_fail": true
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
