// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"context"
	"infra/cmd/shivas/site"
	"infra/libs/skylab/buildbucket"
	ufsUtil "infra/unifiedfleet/app/util"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/protobuf/types/known/structpb"
)

var Calls []*buildbucket.ScheduleLabpackTaskParams

type StubClient struct{}

func (c StubClient) ScheduleLabpackTask(ctx context.Context, params *buildbucket.ScheduleLabpackTaskParams) (string, int64, error) {
	Calls = append(Calls, params)
	return "fake", 0, nil
}

// TestScheduleDeployTaskNamespace tests namespace propogates appropriately
func TestScheduleDeployTaskNamespace(t *testing.T) {
	tests := []struct {
		name         string
		ctx          context.Context
		expectedCall *buildbucket.ScheduleLabpackTaskParams
	}{
		{
			name: "no explicit namespace",
			ctx:  context.Background(),
			expectedCall: &buildbucket.ScheduleLabpackTaskParams{
				UnitName: "test-unit",
				Props: &structpb.Struct{
					Fields: map[string]*structpb.Value{
						"admin_service":       structpb.NewStringValue("skylab-staging-bot-fleet.appspot.com"),
						"configuration":       structpb.NewStringValue(""),
						"enable_recovery":     structpb.NewBoolValue(true),
						"inventory_service":   structpb.NewStringValue("staging.ufs.api.cr.dev"),
						"inventory_namespace": structpb.NewStringValue("os"),
						"no_metrics":          structpb.NewBoolValue(false),
						"no_stepper":          structpb.NewBoolValue(false),
						"task_name":           structpb.NewStringValue("deploy"),
						"unit_name":           structpb.NewStringValue("test-unit"),
						"update_inventory":    structpb.NewBoolValue(true),
					},
				},
				ExtraTags:      []string{"test-session", "task:deploy", "client:shivas", "inventory_namespace:os", "version:prod"},
				BuilderName:    "deploy",
				BuilderProject: "chromeos",
				BuilderBucket:  "labpack_runner",
			},
		},
		{
			name: "explicit namespace",
			ctx:  SetupContext(context.Background(), ufsUtil.OSPartnerNamespace),
			expectedCall: &buildbucket.ScheduleLabpackTaskParams{
				UnitName: "test-unit",
				Props: &structpb.Struct{
					Fields: map[string]*structpb.Value{
						"admin_service":       structpb.NewStringValue(""),
						"configuration":       structpb.NewStringValue(""),
						"enable_recovery":     structpb.NewBoolValue(true),
						"inventory_service":   structpb.NewStringValue("staging.ufs.api.cr.dev"),
						"inventory_namespace": structpb.NewStringValue("os-partner"),
						"no_metrics":          structpb.NewBoolValue(false),
						"no_stepper":          structpb.NewBoolValue(false),
						"task_name":           structpb.NewStringValue("deploy"),
						"unit_name":           structpb.NewStringValue("test-unit"),
						"update_inventory":    structpb.NewBoolValue(true),
					},
				},
				ExtraTags:      []string{"test-session", "task:deploy", "client:shivas", "inventory_namespace:os-partner", "version:prod"},
				BuilderName:    "deploy",
				BuilderProject: "chromeos",
				BuilderBucket:  "labpack_runner",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// t.Parallel() disabled since we have global state used to verify calls
			Calls = []*buildbucket.ScheduleLabpackTaskParams{}
			client := StubClient{}
			err := ScheduleDeployTask(tt.ctx, client, site.Dev, "test-unit", "test-session", false)

			if err != nil {
				t.Errorf("unexpected err: %s", err)
			}
			if diff := cmp.Diff(Calls[0], tt.expectedCall, cmpopts.IgnoreUnexported(structpb.Struct{}, structpb.Value{})); diff != "" {
				t.Errorf("unexpected diff in calls: %s", diff)
			}
		})
	}
}
