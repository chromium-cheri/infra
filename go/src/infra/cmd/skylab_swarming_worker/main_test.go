// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import "testing"

const deploy = "deploy"
const adminRepair = "admin_repair"
const adminReset = "admin_rest"

func TestUpdatesInventory(t *testing.T) {
	a := &args{}

	a.taskName = deploy
	flag := updatesInventory(a)
	if !flag {
		t.Errorf("updatesInventory task was %s - check was incorrect, got: false, expected: true.", a.taskName)
	}

	a.taskName = adminRepair
	flag = updatesInventory(a)
	if !flag {
		t.Errorf("updatesInventory task was %s - check was incorrect, got: false, expected: true.", a.taskName)
	}

	a.taskName = adminReset
	flag = updatesInventory(a)
	if flag {
		t.Errorf("updatesInventory task was %s - check was incorrect, got: true, expected: false.", a.taskName)
	}
}

func TestGetTaskName(t *testing.T) {
	a := &args{}

	a.taskName = adminRepair
	taskName := getTaskName(a)
	if taskName != repairTaskName {
		t.Errorf("taskName was incorrect, got: %s, expected: %s.", taskName, repairTaskName)
	}

	a.taskName = deploy
	taskName = getTaskName(a)
	if taskName != deployTaskName {
		t.Errorf("taskName was incorrect, got: %s, expected: %s.", taskName, deployTaskName)
	}

	a.taskName = adminReset
	taskName = getTaskName(a)
	if taskName != "" {
		t.Errorf("taskName was incorrect, got: %s, expected: empty", taskName)
	}
}

func TestIsDeployTask(t *testing.T) {
	a := &args{}

	a.taskName = deploy
	flag := isDeployTask(a)
	if !flag {
		t.Errorf("task was %s - deployTask check was incorrect, got: false, expected: true.", a.taskName)
	}

	a.taskName = adminRepair
	flag = isDeployTask(a)
	if flag {
		t.Errorf("task was %s - deployTask check was incorrect, got: true, expected: false.", a.taskName)
	}
}

func TestIsRepairTask(t *testing.T) {
	a := &args{}

	a.taskName = adminRepair
	flag := isRepairTask(a)
	if !flag {
		t.Errorf("task was %s - repairTask check was incorrect, got: false, expected: true.", a.taskName)
	}

	a.taskName = deploy
	flag = isRepairTask(a)
	if flag {
		t.Errorf("task was %s - repairTask check was incorrect, got: true, expected: false.", a.taskName)
	}
}
