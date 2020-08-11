// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.package utils

package dutstate

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	ufsProto "infra/unifiedfleet/api/v1/proto"
)

func TestConvertToUFSState(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		in  string
		out ufsProto.State
	}{
		{
			"Ready",
			ufsProto.State_STATE_SERVING,
		},
		{
			"repair_Failed",
			ufsProto.State_STATE_REPAIR_FAILED,
		},
		{
			"Ready ",
			ufsProto.State_STATE_UNSPECIFIED,
		},
	}
	for _, tc := range testcases {
		tc := tc
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			got := convertToUFSState(tc.in)
			if diff := cmp.Diff(tc.out, got); diff != "" {
				t.Errorf("output mismatch (-want +got): %s\n", diff)
			}
		})
	}
}
