// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmdlib

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// GOOD is an arbitrary constant representing the lack of an error.
const GOOD = "GOOD"

// BAD is an arbitrary constant representing an error of some kind.
const BAD = "BAD"

var testValidateSuspiciousHostnameData = []struct {
	in  string
	out string
}{
	{
		"crossk",
		BAD,
	},
	{
		".cros",
		BAD,
	},
	{
		"crossk-chromeos6-row1-rack13-host1",
		BAD,
	},
	{
		"chromeos6-row1-rack13-host1.cros",
		BAD,
	},
	{
		"chromeos6-row1-rack13-host1",
		GOOD,
	},
	{
		"",
		GOOD,
	},
}

func TestValidateSuspiciousHostname(t *testing.T) {
	t.Parallel()
	for _, tt := range testValidateSuspiciousHostnameData {
		t.Run(fmt.Sprintf("(%s)", tt.in), func(t *testing.T) {
			status := BAD
			if e := ValidateSuspiciousHostname(tt.in); e == nil {
				status = GOOD
			}
			diff := cmp.Diff(status, tt.out)
			if diff != "" {
				msg := fmt.Sprintf("unexpected diff (%s)", diff)
				t.Errorf(msg)
			}
		})
	}
}
