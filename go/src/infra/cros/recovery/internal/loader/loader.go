// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package loader provides functionality to load configuration and verify it.
package loader

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/proto"
)

// Load performs loading the configuration source with data validation.
// TODO(otabek@): Add data validation for loaded config.
func Load(ctx context.Context, r io.Reader) (*proto.Configuration, error) {
	if r == nil {
		return nil, errors.Reason("load configuration: reader is not provided").Err()
	}
	var data []byte
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, errors.Annotate(err, "load configuration").Err()
	}
	fmt.Println("hello")
	log.Debug(ctx, "Load configuration: using provided custom config.")
	config := &proto.Configuration{}
	if err := json.Unmarshal(data, config); err != nil {
		return nil, errors.Annotate(err, "load configuration").Err()
	}
	if err := createEmptyActions(ctx, config); err != nil {
		return nil, errors.Annotate(err, "load configuration").Err()
	}
	// TODO(otabek@): Verify if all used exec is exist in recovery.
	return config, nil
}

// createEmptyActions creates action which used by action but not present in the plan's Actions collection.
func createEmptyActions(ctx context.Context, config *proto.Configuration) error {
	for _, p := range config.GetPlans() {
		for n, a := range p.Actions {
			log.Debug(ctx, "Create empty actions for %q.", n)
			createEmptyActionForMissedActions(ctx, p, a.Conditions)
			createEmptyActionForMissedActions(ctx, p, a.Dependencies)
			createEmptyActionForMissedActions(ctx, p, a.RecoveryActions)
		}
		createEmptyActionForMissedActions(ctx, p, p.CriticalActions)
	}
	return nil
}

// createEmptyActionForMissedActions creates action missed in plan's Actions collection.
func createEmptyActionForMissedActions(ctx context.Context, p *proto.Plan, actionNames []string) {
	for _, a := range actionNames {
		if _, ok := p.Actions[a]; !ok {
			p.Actions[a] = createEmptyAction(a)
		}
	}
}

// createEmptyAction creates empty default action for missed actions.
func createEmptyAction(execName string) *proto.Action {
	return &proto.Action{
		ExecName:               execName,
		Conditions:             []string{},
		Dependencies:           []string{},
		ExecTimeoutSeconds:     0,
		ExecExtraArgs:          []string{},
		RecoveryActions:        []string{},
		AllowFailAfterRecovery: false,
		RunControl:             proto.RunControl_RERUN_AFTER_RECOVERY,
	}
}
