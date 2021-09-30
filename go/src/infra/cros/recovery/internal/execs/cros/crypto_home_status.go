// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"encoding/json"
	"strings"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/internal/execs"
)

// cryptoHomeStatus holds info about the tpm(Trusted Platform Module specification)
// portion of the "cryptohome --action=status"
type cryptoHomeStatus struct {
	Tpm map[string]interface{}
}

// ReadCryptoHomeStatusInfo read and parse TPM status information and return cryptoHomeStatus struct to access this information.
// The cryptohome command emits status information in JSON format. It looks something like this:
//  {
//     "installattrs": {
//        ...
//     },
//     "mounts": [ {
//        ...
//     } ],
//     "tpm": {
//        "being_owned": false,
//        "can_connect": true,
//        "can_decrypt": false,
//        "can_encrypt": false,
//        "can_load_srk": true,
//        "can_load_srk_pubkey": true,
//        "enabled": true,
//        "has_context": true,
//        "has_cryptohome_key": false,
//        "has_key_handle": false,
//        "last_error": 0,
//        "owned": true
//     }
//  }
func ReadCryptoHomeStatusInfo(ctx context.Context, args *execs.RunArgs) (*cryptoHomeStatus, error) {
	r := args.Access.Run(ctx, args.ResourceName, "cryptohome --action=status")
	if r.ExitCode != 0 {
		return nil, errors.Reason("read crypto home status info: failed with code %d and %q", r.ExitCode, r.Stderr).Err()
	}
	crypto := cryptoHomeStatus{}
	err := readCryptohomeTPMResult(r.Stdout, &crypto)
	if err != nil {
		return &cryptoHomeStatus{}, errors.Annotate(err, "read crypto home status info: cannot read crypto home status info").Err()
	}
	return &crypto, nil
}

// ReadBoolFromTPMField read tpm field value and convert it into golang type bool value.
func (crypto *cryptoHomeStatus) ReadBoolFromTPMField(tpmField string) (bool, error) {
	value, ok := crypto.Tpm[tpmField]
	if !ok {
		return false, errors.Reason("read bool from tpm field: the field %s cannot be found", tpmField).Err()
	}
	boolValue, okToConvert := value.(bool)
	if !okToConvert {
		return false, errors.Reason("read bool from tpm field: the value of %q is of wrong type", tpmField).Err()
	}
	return boolValue, nil
}

// ReadFloat64FromTPMField read tpm field value and convert it into golang type float64 value.
func (crypto *cryptoHomeStatus) ReadFloat64FromTPMField(tpmField string) (float64, error) {
	value, ok := crypto.Tpm[tpmField]
	if !ok {
		return -1, errors.Reason("read float64 from tpm field: the field %s cannot be found", tpmField).Err()
	}
	floatValue, okToConvert := value.(float64)
	if !okToConvert {
		return -1, errors.Reason("read float64 from tpm field: the value of %q is of wrong type", tpmField).Err()
	}
	return floatValue, nil
}

// readCryptohomeTPMResult read 'cryptohome' json result to cryptoHomeStatus.
func readCryptohomeTPMResult(rawOutput string, crypto *cryptoHomeStatus) error {
	output := strings.TrimSpace(rawOutput)
	if json.Unmarshal([]byte(output), crypto) != nil {
		return errors.Reason("get crypto home tpm info in map: cannot convert command line output to map type").Err()
	}
	return nil
}
