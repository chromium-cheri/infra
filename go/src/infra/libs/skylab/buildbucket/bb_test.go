// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildbucket provides a buildbucket Client with helper methods to schedule the tasks.
package buildbucket

import (
	"reflect"
	"testing"
)

// TestGenerateDims ensures the dims generated reflect the incoming fields.
func TestGenerateDims(t *testing.T) {
	type fields struct {
		UnitName         string
		ExpectedDUTState string
		ExtraDims        map[string]string
		UnitPrefix       string
	}
	tests := []struct {
		name   string
		fields fields
		want   map[string]string
	}{
		{
			name: "only unit name",
			fields: fields{
				UnitName: "test",
			},
			want: map[string]string{
				"id": "crossk-test",
			},
		},
		{
			name: "prefix",
			fields: fields{
				UnitName:   "test",
				UnitPrefix: "prefix",
			},
			want: map[string]string{
				"id": "prefix-test",
			},
		},
		{
			name: "dut state",
			fields: fields{
				UnitName:         "test",
				ExpectedDUTState: "needs_deploy",
			},
			want: map[string]string{
				"id":        "crossk-test",
				"dut_state": "needs_deploy",
			},
		},
		{
			name: "extra dims",
			fields: fields{
				UnitName:  "test",
				ExtraDims: map[string]string{"eli": "cool"},
			},
			want: map[string]string{
				"id":  "crossk-test",
				"eli": "cool",
			},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			params := &ScheduleLabpackTaskParams{
				UnitName:         tt.fields.UnitName,
				ExpectedDUTState: tt.fields.ExpectedDUTState,
				ExtraDims:        tt.fields.ExtraDims,
				UnitPrefix:       tt.fields.UnitPrefix,
			}
			if got := params.generateDims(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ScheduleLabpackTaskParams.generateDims() = %v, want %v", got, tt.want)
			}
		})
	}
}
