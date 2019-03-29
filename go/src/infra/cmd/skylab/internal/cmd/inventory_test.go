// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"reflect"
	"testing"

	"github.com/kylelemons/godebug/pretty"
)

var (
	botDimensionsNonDut = &fleet.BotDimensions{
		Pools:   []string{"wifi"},
		Model:   "whateverModel",
		DutName: "whateverName",
	}

	botDimensionsDut = &fleet.BotDimensions{
		Pools:   []string{"DUT_POOL_CQ"},
		Model:   "whateverModel",
		DutName: "dutCQ",
	}

	bs = []*fleet.BotSummary{
		{
			DutId:      "chromeOS-12",
			DutState:   fleet.DutState_Ready,
			Health:     fleet.Health_Healthy,
			Dimensions: botDimensionsNonDut,
		},
		{
			DutId:      "chromeOS-23",
			DutState:   fleet.DutState_Ready,
			Health:     fleet.Health_Healthy,
			Dimensions: botDimensionsNonDut,
		},
		{
			DutId:      "chromeOS-34",
			DutState:   fleet.DutState_Ready,
			Health:     fleet.Health_Healthy,
			Dimensions: botDimensionsNonDut,
		},
		{
			DutId:      "chromeOS-56",
			DutState:   fleet.DutState_Ready,
			Health:     fleet.Health_Healthy,
			Dimensions: botDimensionsDut,
		},
	}
)

func TestCompileInventoryReport(t *testing.T) {
	t.Parallel()
	got := compileInventoryReport(bs)
	want := &inventoryReport{
		labs: []*inventoryCount{
			{
				name:  "whateverName",
				good:  3,
				bad:   0,
				spare: 0,
			},
			{
				name:  "dutCQ",
				good:  1,
				bad:   0,
				spare: 0,
			},
		},
		models: []*inventoryCount{
			{
				name:  "whateverModel",
				good:  4,
				bad:   0,
				spare: 0,
			},
		},
		modelsByPool: []*dutPoolCount{
			{
				name:  "whateverModel",
				ready: map[int32]int{1: 1},
				total: map[int32]int{1: 1},
			},
		},
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf(`Error: %s`, pretty.Compare(got, want))
	}
}

func TestGetBotLabNumberOnNormalName(t *testing.T) {
	t.Parallel()
	got := getBotLabNumber("chromeos4-rack1-row-2-host3")
	want := "4"
	if got != want {
		t.Errorf(`getBotLabNumber("chromeos4-rack1-row-2-host3") = %s; want %s`, got, want)
	}
}

func TestGetBotLabNumberOnBadName(t *testing.T) {
	t.Parallel()
	got := getBotLabNumber("rack1-row-2-host3")
	want := ""
	if got != want {
		t.Errorf(`getBotLabNumber("chromeos4-rack1-row-2-host3") = %s; want %s`, got, want)
	}
}
