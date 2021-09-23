// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"reflect"
	"testing"

	"go.chromium.org/luci/common/errors"
)

var cryptoTestCases = []struct {
	testName string
	in       string
	map_out  map[string]interface{}
	err_out  error
}{
	{
		"Input Contains TPM Info and TPM info complete",
		`
			{
				"installattrs": {
					"first_install": false,
					"initialized": false,
					"invalid": false,
					"lockbox_index": 8388612,
					"lockbox_nvram_version": 2,
					"secure": true,
					"size": 0,
					"version": 1
				},
				"mounts": [  ],
				"tpm": {
					"being_owned": false,
					"can_connect": true,
					"can_decrypt": false,
					"can_encrypt": false,
					"can_load_srk": true,
					"can_load_srk_pubkey": true,
					"enabled": true,
					"has_context": true,
					"has_cryptohome_key": false,
					"has_key_handle": false,
					"last_error": 0,
					"owned": false,
					"srk_vulnerable_roca": false
				}
			}
		`,
		map[string]interface{}{
			"being_owned":         interface{}(false),
			"can_connect":         interface{}(true),
			"can_decrypt":         interface{}(false),
			"can_encrypt":         interface{}(false),
			"can_load_srk":        interface{}(true),
			"can_load_srk_pubkey": interface{}(true),
			"enabled":             interface{}(true),
			"has_context":         interface{}(true),
			"has_cryptohome_key":  interface{}(false),
			"has_key_handle":      interface{}(false),
			"last_error":          interface{}(float64(0)),
			"owned":               interface{}(false),
			"srk_vulnerable_roca": interface{}(false),
		},
		nil,
	},
	{
		"Input Contains TPM Info and TPM Info In Wrong Format",
		`
			{
				"installattrs": {
					"first_install": false,
					"initialized": false,
					"invalid": false,
					"lockbox_index": 8388612,
					"lockbox_nvram_version": 2,
					"secure": true,
					"size": 0,
					"version": 1
				},
				"mounts": [  ],
				"tpm": {
					"being_owned": wrong format,
					"can_connect": true,
					"can_decrypt": false,
					"can_encrypt": false,
					"can_load_srk": true,
					"can_load_srk_pubkey": true,
					"enabled": true,
					"has_context": true,
					"has_cryptohome_key": false,
					"has_key_handle": false,
					"last_error": 0,
					"owned": false,
					"srk_vulnerable_roca": false
				}
			}
		`,
		nil,
		errors.Reason("get crypto home tpm info in map: cannot convert command line output to map type").Err(),
	},
	{
		"Input Does Not Contain TPM Info",
		`
			{
				"installattrs": {
					"first_install": false,
					"initialized": false,
					"invalid": false,
					"lockbox_index": 8388612,
					"lockbox_nvram_version": 2,
					"secure": true,
					"size": 0,
					"version": 1
				},
				"mounts": [  ]
			}
		`,
		nil,
		errors.Reason("get crypto home tpm info in map: no tpm info found").Err(),
	},
}

func TestGetCrptoHomeTPMInfoInMap(t *testing.T) {
	t.Parallel()
	for _, tt := range cryptoTestCases {
		tt := tt
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			actualResult, actualErr := getCrptoHomeTPMInfoInMap(tt.in)
			// check for when both expected and actual error are nil
			if (actualErr == nil || tt.err_out == nil) && (actualErr != tt.err_out) {
				t.Errorf("test get crypto home tpm info in map: \n got map of %q and error of %q, \n want map of %q and error of %q", actualResult, actualErr, tt.map_out, tt.err_out)
				return
			}
			// check for when both expected and actual error are not nil
			if actualErr != nil && tt.err_out != nil && (actualErr.Error() != tt.err_out.Error() || !reflect.DeepEqual(actualResult, tt.map_out)) {
				t.Errorf("test get crypto home tpm info in map: \n got map of %q and error of %q, \n want map of %q and error of %q", actualResult, actualErr, tt.map_out, tt.err_out)
			}
		})
	}
}
