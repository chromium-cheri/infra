// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package botinfo implements opening and closing a bot's botinfo stored on
// disk.
package botinfo

import (
	"fmt"
	"context"
	"io/ioutil"
	"path/filepath"

	"go.chromium.org/luci/common/errors"

	"infra/cmd/skylab_swarming_worker/internal/swmbot"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
	ufsProto "infra/unifiedfleet/api/v1/proto"
)

// Store holds a bot's botinfo and adds a Close method.
type Store struct {
	ctx          context.Context
	swmbot.LocalState
	bot *swmbot.Info
}

// Close writes the BotInfo back to disk.  This method does nothing on
// subsequent calls.  This method is safe to call on a nil pointer.
func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	if s.bot == nil {
		return nil
	}
	err := s.updateDutState()
	if err != nil {
		return errors.Annotate(err, "close botinfo").Err()
	}
	data, err := swmbot.Marshal(&s.LocalState)
	if err != nil {
		return errors.Annotate(err, "close botinfo").Err()
	}
	if err := ioutil.WriteFile(botinfoFilePath(s.bot), data, 0666); err != nil {
		return errors.Annotate(err, "close botinfo").Err()
	}
	s.bot = nil
	return nil
}

// Open loads the BotInfo for the Bot.  The BotInfo should be closed
// afterward to write it back.
func Open(ctx context.Context, b *swmbot.Info) (*Store, error) {
	s := Store{
		ctx: ctx,
		bot: b
	}
	data, err := ioutil.ReadFile(botinfoFilePath(b))
	if err != nil {
		return nil, errors.Annotate(err, "open botinfo").Err()
	}
	if err := swmbot.Unmarshal(data, &s.LocalState); err != nil {
		return nil, errors.Annotate(err, "open botinfo").Err()
	}

	return &s, nil
}

// updateDutState send bot state to the UFS service. 
func (s *Store) updateDutState() {
	if s.LocalState.HostState == "" {
		log.Printf("HostState is empty")
		return
	}
	ufsClient, err : = swmbot.UFSClient(s.ctx, s.bot)
	if err != nil {

	}

	resourceName := 
	res, err := ufsClient.UpdateState(ctx, &ufsAPI.UpdateStateRequest{
		State: &ufsProto.StateRecord{
			ResourceName: resourceName,
			State:        ufsProto.State(stateValue), //ufsProto.State_STATE_SERVING,
		},
	})
	if err != nil {

	}
}

func convertState(state swbot.HostState) (ufsProto.State, error) {
	switch state {
	case swbot.HostReady:
		return ufsProto.State_STATE_SERVING
	case swbot.HostNeedsReset:
		return ufsProto.State_STATE_NEEDS_RESET
	case swbot.HostNeedsRepair:		
		return ufsProto.State_STATE_NEEDS_REPAIR
	case swbot.HostRepairFailed:
		return ufsProto.State_STATE_REPAIR_FAILED
	case swbot.HostNeedsDeploy:
		return ufsProto.State_STATE_REGISTERED
	case swbot.HostNeedsManualRepair:
		return ufsProto.State_STATE_DISABLED
	case swbot.HostManualRepair:
		return ufsProto.State_STATE_DEPLOYED_TESTING
	case swbot.HostNeedsReplacement:
		return ufsProto.State_STATE_DECOMMISSIONED, nil
	case swbot.HostReserved:
		return ufsProto.State_STATE_RESERVED, nil
	}
	errors.Annotate(err, "open botinfo").Err()
}

// botinfoFilePath returns the path for caching dimensions for the given bot.
func botinfoFilePath(b *swmbot.Info) string {
	return filepath.Join(botinfoDirPath(b), fmt.Sprintf("%s.json", b.DUTID))
}

// botinfoDir returns the path to the cache directory for the given bot.
func botinfoDirPath(b *swmbot.Info) string {
	return filepath.Join(b.AutotestPath, "swarming_state")
}
