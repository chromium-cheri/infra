// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import "google.golang.org/protobuf/types/known/durationpb"

func crosStrictAuditActions(m map[string]*Action) map[string]*Action {
	if m == nil {
		m = map[string]*Action{}
	}
	m["Strict audit of USB drive"] = &Action{
		Docs: []string{
			"This action will detect whether or not the USB drive is in working condition and fail the task if it isn't",
		},
		Dependencies:           []string{},
		ExecName:               "dut_audit_usbkey",
		ExecTimeout:            &durationpb.Duration{Seconds: 7300},
		AllowFailAfterRecovery: false,
	}
	return m
}
