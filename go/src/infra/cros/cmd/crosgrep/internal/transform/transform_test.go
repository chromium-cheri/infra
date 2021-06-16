// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestBBRecordRoundTrip(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		data *skylab_test_runner.Result
	}{
		{
			name: "empty",
			data: &skylab_test_runner.Result{},
		},
		{
			name: "nontrivial harness",
			data: &skylab_test_runner.Result{
				Harness: &skylab_test_runner.Result_AutotestResult{},
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			original := testCase.data
			encoded, err := marshalBBRecord(original)
			if err != nil {
				t.Error(err)
			}
			decoded, err := UnmarshalBBRecord(encoded)
			if err != nil {
				t.Error(err)
			}
			if diff := cmp.Diff(original, decoded, protocmp.Transform()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
