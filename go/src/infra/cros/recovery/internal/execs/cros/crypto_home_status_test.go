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
	testName      string
	in            string
	updatedCrypto *cryptoHomeStatus
	err_out       error
}{
	{
		"Input Contains TPM Info and TPM info complete",
		`
			{
				"installattrs": {
					"first_install": false,
					"initialized": false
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
		&cryptoHomeStatus{
			Tpm: map[string]interface{}{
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
		},
		nil,
	},
	{
		"Input Contains TPM Info and TPM Info In Wrong Format",
		`
			{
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
}

func TestReadCryptohomeTPMResult(t *testing.T) {
	t.Parallel()
	for _, tt := range cryptoTestCases {
		tt := tt
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			crypto := cryptoHomeStatus{}
			actualErr := readCryptohomeTPMResult(tt.in, &crypto)
			if actualErr == nil && tt.err_out == nil {
				if !reflect.DeepEqual(crypto, *tt.updatedCrypto) {
					t.Errorf("test read crypto home tpm result: cryptoHomeStatus struct mismatch: got %q, want %q", crypto, tt.updatedCrypto)
				}
				return
			}
			if actualErr != nil && tt.err_out != nil {
				if actualErr.Error() != tt.err_out.Error() {
					t.Errorf("test read crypto home tpm result: error messege mismatch: got %q, want %q", actualErr, tt.err_out)
				}
				return
			}
			t.Errorf("test read crpto home tpm result: error mismatch: got %q, want %q", actualErr, tt.err_out)
		})
	}
}
