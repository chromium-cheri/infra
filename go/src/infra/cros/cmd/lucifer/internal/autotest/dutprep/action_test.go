// Copyright 2019 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dutprep

import (
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestSortActions(t *testing.T) {
	var cases = []struct {
		in   []Action
		want []Action
	}{
		{
			in:   []Action{ServoVerification, StageUSB, InstallTestImage, InstallFirmware, VerifyRecoveryMode, SetupLabstation, UpdateLabel, RunPreDeployVerification},
			want: []Action{ServoVerification, StageUSB, InstallTestImage, InstallFirmware, VerifyRecoveryMode, SetupLabstation, UpdateLabel, RunPreDeployVerification},
		},
		{
			in:   []Action{InstallTestImage, SetupLabstation, InstallFirmware, UpdateLabel, VerifyRecoveryMode, RunPreDeployVerification, StageUSB, ServoVerification},
			want: []Action{ServoVerification, StageUSB, InstallTestImage, InstallFirmware, VerifyRecoveryMode, SetupLabstation, UpdateLabel, RunPreDeployVerification},
		},
		{
			in:   []Action{InstallTestImage, StageUSB},
			want: []Action{StageUSB, InstallTestImage},
		},
	}

	for _, c := range cases {
		assert.That(t, SortActions(c.in), should.Match(c.want))
	}
}
