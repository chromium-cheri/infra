// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package peripherals

import (
	"testing"
)

func TestAmtManager(t *testing.T) {
	t.Parallel()

	t.Run("cleanAndValidateFlags", func(t *testing.T) {
		t.Run("valid", func(t *testing.T) {
			goodTests := []struct {
				cmd *manageAmtManagerCmd
			}{
				{cmd: &manageAmtManagerCmd{dutName: "dut1", amtHostname: "192.168.231.123"}},
			}
			for _, tt := range goodTests {
				err := tt.cmd.cleanAndValidateFlags()
				if err != nil {
					t.Errorf("cleanAndValidateFlags got error: %v; want: nil", err)
					continue
				}
			}
		})
		t.Run("invalid", func(t *testing.T) {
			errTests := []struct {
				cmd  *manageAmtManagerCmd
				want []string
			}{
				{
					cmd:  &manageAmtManagerCmd{amtHostname: "192.168.231.123"},
					want: []string{errDUTMissing},
				},
				{
					cmd:  &manageAmtManagerCmd{dutName: " ", amtHostname: "192.168.231.123"},
					want: []string{errDUTMissing},
				},
				{
					cmd:  &manageAmtManagerCmd{dutName: "dut"},
					want: []string{errNoHostname},
				},
				{
					cmd:  &manageAmtManagerCmd{dutName: "dut", amtHostname: " "},
					want: []string{errNoHostname},
				},
				{
					cmd:  &manageAmtManagerCmd{mode: actionDelete},
					want: []string{errDUTMissing},
				},
			}
			for _, tt := range errTests {
				err := tt.cmd.cleanAndValidateFlags()
				if err == nil {
					t.Errorf("cleanAndValidateFlags = nil; want errors: %v", tt.want)
					continue
				}
			}
		})
	})

	t.Run("add action", func(t *testing.T) {
		// Valid case
		c := &manageAmtManagerCmd{
			dutName:     "dut",
			amtHostname: "192.168.231.123",
			mode:        actionAdd,
		}
		t.Run("valid createAmtManager", func(t *testing.T) {
			_, err := c.createAmtManager()
			if err != nil {
				t.Errorf("unable to create AMT manager: %v; want nil", err)
			}

		})
		t.Run("valid runAmtManagerAction", func(t *testing.T) {
			_, err := c.runAmtManagerAction()
			if err != nil {
				t.Errorf("unable to add  AMT manager: %v; want nil", err)
			}
		})
	})

	t.Run("delete action", func(t *testing.T) {
		// Valid case
		c := &manageAmtManagerCmd{
			dutName: "dut",
			mode:    actionDelete,
		}
		t.Run("valid runAmtManagerAction", func(t *testing.T) {
			res, err := c.runAmtManagerAction()
			if err != nil {
				t.Errorf("unable to delete AMT manager: %v; want nil", err)
			}
			if res != nil {
				t.Errorf("AMT manager not deleted got: %v; want nil", err)
			}
		})
	})
}
