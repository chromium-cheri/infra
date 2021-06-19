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
        "dut_ssh"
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
        }
      }
    },
    "repair_servo": {
      "verifiers": [
        "deep_dependencies_action",
        "servo_host_ping",
        "servo_host_ssh",
        "servo_host_fail"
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
