// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestActions(t *testing.T) {
	t.Parallel()
	actionsCases := []struct {
		name string
		in   auditRun
		out  string
	}{
		{
			"all",
			auditRun{},
			"verify-dut-storage,verify-servo-usb-drive,verify-servo-fw",
		},
		{
			"all-2",
			auditRun{
				runOnlyVerifyServoUSB:   true,
				runOnlyVerifyDUTStorage: true,
				runOnlyVerifyServoFw:    true,
			},
			"verify-dut-storage,verify-servo-usb-drive,verify-servo-fw",
		},
		{
			"runOnlyVerifyServoUSB",
			auditRun{
				runOnlyVerifyServoUSB: true,
			},
			"verify-servo-usb-drive",
		},
		{
			"runOnlyVerifyDUTStorage",
			auditRun{
				runOnlyVerifyDUTStorage: true,
			},
			"verify-dut-storage",
		},
		{
			"runOnlyVerifyServoFw",
			auditRun{
				runOnlyVerifyServoFw: true,
			},
			"verify-servo-fw",
		},
	}
	for _, tt := range actionsCases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.in.actions()
			if diff := cmp.Diff(tt.out, got); diff != "" {
				t.Errorf("%q output mismatch (-want +got): %s\n", tt.name, diff)
			}
		})
	}
}
