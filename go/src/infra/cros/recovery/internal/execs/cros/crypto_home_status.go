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
// portion of the cryptohome --action=status
type cryptoHomeStatus struct {
	tpm map[string]interface{}
}

// ReadCryptoHomeStatusInfo initialize and return a new cryptoHomeStatus sturct.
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
	tpmMap, err := getCrptoHomeTPMInfoInMap(r.Stdout)
	if err != nil {
		return &cryptoHomeStatus{}, errors.Annotate(err, "read crypto home status info: cannot read crypto home status info").Err()
	}
	return &cryptoHomeStatus{
		tpm: tpmMap,
	}, nil
}

// TpmEnabled returns whether the tpm is enabled.
func (crypto *cryptoHomeStatus) TpmEnabled() (bool, error) {
	value, ok := crypto.tpm["enabled"]
	if !ok {
		return false, errors.Reason(`tpm enabled: the field "enabled" cannot be found`).Err()
	}
	enabled, okToConvert := value.(bool)
	if !okToConvert {
		return false, errors.Reason(`tpm enabled: the value of "enabled" is of wrong type`).Err()
	}
	return enabled, nil
}

// TpmCanConnect returns whether the tpm can connect.
func (crypto *cryptoHomeStatus) TpmCanConnect() (bool, error) {
	value, ok := crypto.tpm["can_connect"]
	if !ok {
		return false, errors.Reason(`tpm can connect: the field "can_connect" cannot be found`).Err()
	}
	canConnect, okToConvert := value.(bool)
	if !okToConvert {
		return false, errors.Reason(`tpm can connect: the value of "can_connect" is of wrong type`).Err()
	}
	return canConnect, nil
}

// TpmOwned returns whether the tpm is owned.
func (crypto *cryptoHomeStatus) TpmOwned() (bool, error) {
	value, ok := crypto.tpm["owned"]
	if !ok {
		return false, errors.Reason(`tpm owned: the field "owned" cannot be found`).Err()
	}
	owned, okToConvert := value.(bool)
	if !okToConvert {
		return false, errors.Reason(`tpm owned: the value of "owned" is of wrong type`).Err()
	}
	return owned, nil
}

// TpmCanLoadSrk returns whether the tpm can load srk.
func (crypto *cryptoHomeStatus) TpmCanLoadSrk() (bool, error) {
	value, ok := crypto.tpm["can_load_srk"]
	if !ok {
		return false, errors.Reason(`tpm can load srk: the field "can_load_srk" cannot be found`).Err()
	}
	canLoadSrk, okToConvert := value.(bool)
	if !okToConvert {
		return false, errors.Reason(`tpm can load srk: the value of "can_load_srk" is of wrong type`).Err()
	}
	return canLoadSrk, nil
}

// TpmCanLoadSrkPubkey returns whether the tpm can load srk pub key.
func (crypto *cryptoHomeStatus) TpmCanLoadSrkPubkey() (bool, error) {
	value, ok := crypto.tpm["can_load_srk_pubkey"]
	if !ok {
		return false, errors.Reason(`tpm can load srk pub key: the field "can_load_srk_pubkey" cannot be found`).Err()
	}
	canLoadSrkPubkey, okToConvert := value.(bool)
	if !okToConvert {
		return false, errors.Reason(`tpm can load srk pub key: the value of "can_load_srk_pubkey" is of wrong type`).Err()
	}
	return canLoadSrkPubkey, nil
}

// TpmLastError returns the value of the tpm last error: 0 or 1.
func (crypto *cryptoHomeStatus) TpmLastError() (float64, error) {
	value, ok := crypto.tpm["last_error"]
	if !ok {
		return -1, errors.Reason(`tpm last error: the tpm's field "last_error" cannot be found`).Err()
	}
	lastErrorValue, okToConvert := value.(float64)
	if !okToConvert {
		return -1, errors.Reason(`tpm last error: the tpm's value of "can_load_srk_pubkey" is of wrong type`).Err()
	}
	return lastErrorValue, nil
}

// getCrptoHomeTPMInfoInMap is a helper function to get crypto home tpm info for ReadCryptoHomeStatusInfo().
func getCrptoHomeTPMInfoInMap(rawOutput string) (map[string]interface{}, error) {
	output := strings.TrimSpace(rawOutput)
	tpmMap := make(map[string]interface{})
	if json.Unmarshal([]byte(output), &tpmMap) != nil {
		return nil, errors.Reason("get crypto home tpm info in map: cannot convert command line output to map type").Err()
	}
	tpmInfo, containTPM := tpmMap["tpm"]
	if !containTPM {
		return nil, errors.Reason("get crypto home tpm info in map: no tpm info found").Err()
	}
	tpmMap, okToConvert := tpmInfo.(map[string]interface{})
	if !okToConvert {
		return nil, errors.Reason("get crypto home tpm info in map: tpm info in wrong format").Err()
	}
	return tpmMap, nil
}
