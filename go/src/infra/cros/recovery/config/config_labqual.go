// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

func ALVerifyConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanServo,
		},
		Plans: map[string]*Plan{
			PlanServo: setAllowFail(servoRepairPlan(), false),
		},
	}
}
