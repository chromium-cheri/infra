// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parse_test

// This sample output is derived from a real run_suite task.
const fullSample = `
trampoline to skylab is not enabled.
Autotest instance created: cautotest
06-26-2019 [00:57:55] Created suite job: http://cautotest/afe/#tab_id=view_job&object_id=318938650
@@@STEP_LINK@Link to suite@http://cautotest/afe/#tab_id=view_job&object_id=318938650@@@
Created task id: 318938650
06-26-2019 [13:09:59] Suite job is finished.
06-26-2019 [13:09:59] Start collecting test results and dump them to json.
Suite job                                             [ PASSED ]
cheets_CTS_N.7.1_r27.arm.CtsAccountManagerTestCases   [ PASSED ]
cheets_ClobberStateful                                [ PASSED ]
cheets_ContainerSmokeTest                             [ PASSED ]
cheets_LoginScreen                                    [ PASSED ]
cheets_NotificationTest                               [ PASSED ]
cheets_Midis                                          [ PASSED ]
cheets_SELinuxTest                                    [ PASSED ]
cheets_ContainerMount                                 [ PASSED ]
cheets_AndroidToChromeIntents                         [ PASSED ]
cheets_KeyboardTest                                   [ PASSED ]
cheets_SettingsBridge                                 [ PASSED ]
cheets_MediaPlayerVideoHWDecodeUsed                   [ PASSED ]
cheets_FileSystemPermissions                          [ PASSED ]
graphics_Idle.arc                                     [ PASSED ]
cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases     [ PASSED ]
cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases       retry_count: 1
cheets_GTS.6.0_r4.GtsMemory                           [ PASSED ]
cheets_GTS.6.0_r4.GtsMemory                             retry_count: 1

Suite timings:
Downloads started at 2019-06-26 00:57:50
Payload downloads ended at 2019-06-26 00:57:53
Suite started at 2019-06-26 01:00:54
Artifact downloads ended (at latest) at 2019-06-26 01:01:00
Testing started at 2019-06-26 01:09:20
Testing ended at 2019-06-26 01:47:42


Links to test logs:
Suite job http://cautotest/tko/retrieve_logs.cgi?job=/results/318938650-akeshet/
cheets_CTS_N.7.1_r27.arm.CtsAccountManagerTestCases http://cautotest/tko/retrieve_logs.cgi?job=/results/318940071-akeshet/
cheets_ClobberStateful http://cautotest/tko/retrieve_logs.cgi?job=/results/318940072-akeshet/
cheets_ContainerSmokeTest http://cautotest/tko/retrieve_logs.cgi?job=/results/318940074-akeshet/
cheets_LoginScreen http://cautotest/tko/retrieve_logs.cgi?job=/results/318940076-akeshet/
cheets_NotificationTest http://cautotest/tko/retrieve_logs.cgi?job=/results/318940080-akeshet/
cheets_Midis http://cautotest/tko/retrieve_logs.cgi?job=/results/318940086-akeshet/
cheets_SELinuxTest http://cautotest/tko/retrieve_logs.cgi?job=/results/318940091-akeshet/
cheets_ContainerMount http://cautotest/tko/retrieve_logs.cgi?job=/results/318940099-akeshet/
cheets_AndroidToChromeIntents http://cautotest/tko/retrieve_logs.cgi?job=/results/318940107-akeshet/
cheets_KeyboardTest http://cautotest/tko/retrieve_logs.cgi?job=/results/318940114-akeshet/
cheets_SettingsBridge http://cautotest/tko/retrieve_logs.cgi?job=/results/318940123-akeshet/
cheets_MediaPlayerVideoHWDecodeUsed http://cautotest/tko/retrieve_logs.cgi?job=/results/318940133-akeshet/
cheets_FileSystemPermissions http://cautotest/tko/retrieve_logs.cgi?job=/results/318940143-akeshet/
graphics_Idle.arc http://cautotest/tko/retrieve_logs.cgi?job=/results/318940152-akeshet/
cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases http://cautotest/tko/retrieve_logs.cgi?job=/results/318955556-akeshet/
cheets_GTS.6.0_r4.GtsMemory http://cautotest/tko/retrieve_logs.cgi?job=/results/318958520-akeshet/


Reason: Tests were retried.

 06-26-2019 [13:10:27] Output below this line is for buildbot consumption:
@@@STEP_LINK@[Test-Logs]: cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases: retry_count: 1, GOOD: completed successfully@http://cautotest/tko/retrieve_logs.cgi?job=/results/318955556-akeshet/@@@
@@@STEP_LINK@[Test-History]: cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases@https://stainless.corp.google.com/search?test=^cheets\_CTS\_N\.7\.1\_r27\.arm\.CtsAccelerationTestCases$&first_date=2019-05-29&last_date=2019-06-26&row=model&col=build&view=matrix@@@
@@@STEP_LINK@[Test-Logs]: cheets_GTS.6.0_r4.GtsMemory: retry_count: 1, GOOD: completed successfully@http://cautotest/tko/retrieve_logs.cgi?job=/results/318958520-akeshet/@@@
@@@STEP_LINK@[Test-History]: cheets_GTS.6.0_r4.GtsMemory@https://stainless.corp.google.com/search?test=^cheets\_GTS\.6\.0\_r4\.GtsMemory$&first_date=2019-05-29&last_date=2019-06-26&row=model&col=build&view=matrix@@@
Will return from run_suite with status: WARNING

#JSON_START#{"autotest_instance": "cautotest", "return_code": 2, "return_message": "Tests were retried.", "suite_job_id": 318938650, "suite_timings": {"artifact_download_end": "2019-06-26 01:01:00", "download_start": "2019-06-26 00:57:50", "payload_download_end": "2019-06-26 00:57:53", "suite_start": "2019-06-26 01:00:54", "tests_end": "2019-06-26 01:47:42", "tests_start": "2019-06-26 01:09:20"}, "tests": {"Suite job": {"attributes": [], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318938650-akeshet/", "reason": "", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_AndroidToChromeIntents": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940107-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases": {"attributes": ["suite:arc-cts", "suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318955556-akeshet/", "reason": "completed successfully", "retry_count": 1, "retry_dashboard_link": "https://wmatrix.googleplex.com/retry_teststats/?days_back=30&tests=cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases", "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD", "wmatrix_link": "https://wmatrix.googleplex.com/retry_teststats/?days_back=30&tests=cheets_CTS_N.7.1_r27.arm.CtsAccelerationTestCases"}, "cheets_CTS_N.7.1_r27.arm.CtsAccountManagerTestCases": {"attributes": ["suite:arc-cts", "suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940071-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_ClobberStateful": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940072-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_ContainerMount": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940099-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_ContainerSmokeTest": {"attributes": ["suite:smoke", "suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940074-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_FileSystemPermissions": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940143-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_GTS.6.0_r4.GtsMemory": {"attributes": ["suite:bvt-arc", "suite:smoke", "suite:arc-gts", "subsystem:default", "suite:bvt-perbuild"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318958520-akeshet/", "reason": "completed successfully", "retry_count": 1, "retry_dashboard_link": "https://wmatrix.googleplex.com/retry_teststats/?days_back=30&tests=cheets_GTS.6.0_r4.GtsMemory", "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD", "wmatrix_link": "https://wmatrix.googleplex.com/retry_teststats/?days_back=30&tests=cheets_GTS.6.0_r4.GtsMemory"}, "cheets_KeyboardTest": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940114-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_LoginScreen": {"attributes": ["suite:smoke", "suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940076-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_MediaPlayerVideoHWDecodeUsed": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940133-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_Midis": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940086-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_NotificationTest": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940080-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_SELinuxTest": {"attributes": ["suite:smoke", "suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940091-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "cheets_SettingsBridge": {"attributes": ["suite:smoke", "suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940123-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}, "graphics_Idle.arc": {"attributes": ["suite:bvt-arc", "subsystem:default"], "link_to_logs": "http://cautotest/tko/retrieve_logs.cgi?job=/results/318940152-akeshet/", "reason": "completed successfully", "retry_count": 0, "sponge_url": "http://tests/51ba8f2f-ab8f-453b-af35-4e933318a185", "status": "GOOD"}}}#JSON_END#
`
