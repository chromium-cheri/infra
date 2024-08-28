// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package peripherals

import (
	"strings"
	"testing"

	"go.chromium.org/luci/common/errors"
)

type stubPasswordReader struct {
	Password string
}

// Stubs out user inputted password.
//
// Set pr.Password to empty to return an error.
func (pr stubPasswordReader) ReadPassword() (string, error) {
	if pr.Password == "" {
		return "", errors.New("failed to read password")
	}
	return pr.Password, nil
}

func TestAmtManager(t *testing.T) {
	t.Parallel()

	t.Run("cleanAndValidateFlags", func(t *testing.T) {
		t.Run("valid", func(t *testing.T) {
			goodTests := []struct {
				cmd *manageAmtManagerCmd
			}{
				{cmd: &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@ssword1"}, dutName: "dut1", amtHostname: "192.168.231.123"}},
			}
			for _, tt := range goodTests {
				err := tt.cmd.cleanAndValidateFlags()
				if err != nil {
					t.Errorf("cleanAndValidateFlags got error: %v; want nil", err)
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
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@ssword1"}, amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{errDUTMissing},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@ssword1"}, dutName: " ", amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{errDUTMissing},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@ssword1"}, dutName: "dut", mode: actionAdd},
					want: []string{"'-amt-hostname' is required"},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@ssword1"}, dutName: "dut", amtHostname: " ", mode: actionAdd},
					want: []string{"'-amt-hostname' is required"},
				},
				{
					cmd:  &manageAmtManagerCmd{mode: actionDelete},
					want: []string{errDUTMissing},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: ""}, dutName: "dut1", amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{"failed to read password"},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@ss word1"}, dutName: "dut1", amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{"password must only contain alphanumeric characters or symbols"},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "Password1"}, dutName: "dut1", amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{"password must contain at least one special char"},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "p@ssword1"}, dutName: "dut1", amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{"password must contain at least one upper-case letter"},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@ssword"}, dutName: "dut1", amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{"password must contain at least one digit"},
				},
				{
					cmd:  &manageAmtManagerCmd{pr: stubPasswordReader{Password: "P@SSWORD1"}, dutName: "dut1", amtHostname: "192.168.231.123", mode: actionAdd},
					want: []string{"password must contain at least one lower-case letter"},
				},
			}
			for _, tt := range errTests {
				err := tt.cmd.cleanAndValidateFlags()
				if err == nil {
					t.Errorf("cleanAndValidateFlags got nil; want errors: %v", tt.want)
					continue
				}
				for _, errStr := range tt.want {
					if !strings.Contains(err.Error(), errStr) {
						t.Errorf("cleanAndValidateFlags = %q; want err %q included", err, errStr)
					}
				}
			}
		})
	})

	t.Run("add action", func(t *testing.T) {
		// Valid case
		cmd := &manageAmtManagerCmd{
			pr:          stubPasswordReader{Password: "P@ssword1"},
			dutName:     "dut",
			amtHostname: "192.168.231.123",
			mode:        actionAdd,
		}
		t.Run("cleanAndValidateFlags", func(t *testing.T) {
			if err := cmd.cleanAndValidateFlags(); err != nil {
				t.Errorf("cleanAndValidateFlags got error: %v; want nil", err)
			}
		})
	})

	t.Run("delete action", func(t *testing.T) {
		// Valid case
		cmd := &manageAmtManagerCmd{
			dutName: "dut",
			mode:    actionDelete,
		}
		t.Run("cleanAndValidateFlags", func(t *testing.T) {
			if err := cmd.cleanAndValidateFlags(); err != nil {
				t.Errorf("cleanAndValidateFlags got error: %v; want nil", err)
			}
		})
	})
}
