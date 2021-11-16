// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package repair

import (
	"context"

	"infra/libs/skylab/buildbucket"

	structbuilder "google.golang.org/protobuf/types/known/structpb"
)

type Params struct {
	UnitName         string
	TaskName         string
	EnableRecovery   bool
	AdminService     string
	InventoryService string
	UpdateInventory  bool
	NoStepper        bool
	NoMetrics        bool
	Configuration    string
}

func (p *Params) AsMap() map[string]interface{} {
	return map[string]interface{}{
		"unit_name":         p.UnitName,
		"task_name":         p.TaskName,
		"enable_recovery":   p.EnableRecovery,
		"admin_service":     p.AdminService,
		"inventory_service": p.InventoryService,
		"update_inventory":  p.UpdateInventory,
		"no_stepper":        p.NoStepper,
		"no_metrics":        p.NoMetrics,
		"configuration":     p.Configuration,
	}
}

func ScheduleTask(ctx context.Context, client *buildbucket.Client, params *Params) (int64, error) {
	props, err := structbuilder.NewStruct(params.AsMap())
	if err != nil {
		return 0, err
	}
	taskID, err := client.ScheduleLabpackTask(ctx, params.UnitName, props)
	if err != nil {
		return 0, err
	}
	return taskID, nil
}
