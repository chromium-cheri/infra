// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

var dutStateWeights = map[string]int{
	"unknown":             0,
	"ready":               1,
	"needs_reset":         2,
	"needs_repair":        3,
	"repair_failed":       4,
	"needs_manual_repair": 5,
	"needs_deploy":        6,
	"needs_replacement":   7,
	"reserved":            8,
	"deploying":           9,
	"manual_repair":       10,
}

var suStateMap = map[int]string{
	0:  "unknown",
	1:  "ready",
	2:  "needs_reset",
	3:  "needs_repair",
	4:  "repair_failed",
	5:  "needs_manual_repair",
	6:  "needs_deploy",
	7:  "needs_replacement",
	8:  "reserved",
	9:  "deploying",
	10: "manual_repair",
}

func SchedulingUnitDutState(states []string) string {
	record := 0
	for _, s := range states {
		if dutStateWeights[s] > record {
			record = dutStateWeights[s]
		}
	}
	return suStateMap[record]
}
