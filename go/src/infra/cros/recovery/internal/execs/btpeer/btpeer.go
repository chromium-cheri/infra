// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package btpeer

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/scopes"

	"infra/cros/recovery/tlw"
)

// activeHost finds active host related to the executed plan.
func activeHost(resource string, chromeos *tlw.ChromeOS) (*tlw.BluetoothPeer, error) {
	for _, btp := range chromeos.GetBluetoothPeers() {
		if btp.GetName() == resource {
			return btp, nil
		}
	}
	return nil, errors.Reason("active host: host not found").Err()
}

func getBtpeerExecState(ctx context.Context, info *execs.ExecInfo) (*tlw.BluetoothPeerExecState, error) {
	btpeer, err := activeHost(info.GetActiveResource(), info.GetChromeos())
	if err != nil {
		return nil, errors.Annotate(err, "failed to get active btpeer host").Err()
	}
	btpeerExecStateKey := "btpeer_exec_state/" + info.GetActiveResource()
	var btpeerExecState *tlw.BluetoothPeerExecState
	if state, ok := scopes.ReadConfigParam(ctx, btpeerExecStateKey); !ok {
		btpeerExecState = &tlw.BluetoothPeerExecState{
			Btpeer:     btpeer,
			Chameleond: &tlw.BluetoothPeerExecState_Chameleond{},
		}
		scopes.PutConfigParam(ctx, btpeerExecStateKey, btpeerExecState)
	} else {
		btpeerExecState, ok = state.(*tlw.BluetoothPeerExecState)
		if !ok {
			return nil, errors.Reason("failed to cast config param with key %q to a BluetoothPeerExecState", btpeerExecStateKey).Err()
		}
		if btpeerExecState.GetBtpeer() != btpeer {
			return nil, errors.Reason("BluetoothPeerExecState.Btpeer does not match active btpeer host").Err()
		}
		if btpeerExecState.GetChameleond() == nil {
			return nil, errors.Reason("BluetoothPeerExecState.Chameleond is nil").Err()
		}
	}
	return btpeerExecState, nil
}
