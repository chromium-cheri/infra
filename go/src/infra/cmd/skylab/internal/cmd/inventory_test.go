// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bytes"
	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/libs/skylab/inventory"
	"io"
	"reflect"
	"testing"

	"github.com/kylelemons/godebug/pretty"
)

func TestCompileInventoryReport(t *testing.T) {
	var (
		botDimensions1 = &fleet.BotDimensions{
			Pools:   []string{"wifi"},
			Model:   "model1",
			DutName: "name1",
		}

		botDimensions2 = &fleet.BotDimensions{
			Pools:   []string{"wifi", "LTE"},
			Model:   "model2",
			DutName: "name2",
		}

		botDimensionsDut1 = &fleet.BotDimensions{
			Pools:   []string{"DUT_POOL_CQ"},
			Model:   "model1",
			DutName: "dutCQ",
		}

		botDimensionsDut2 = &fleet.BotDimensions{
			Pools:   []string{"DUT_POOL_SUITES"},
			Model:   "model1",
			DutName: "dutSUITES",
		}

		bs = []*fleet.BotSummary{
			{
				DutId:      "chromeOS-12",
				DutState:   fleet.DutState_Ready,
				Health:     fleet.Health_Healthy,
				Dimensions: botDimensions1,
			},
			{
				DutId:      "chromeOS-23",
				DutState:   fleet.DutState_Ready,
				Health:     fleet.Health_Healthy,
				Dimensions: botDimensions1,
			},
			{
				DutId:      "chromeOS-34",
				DutState:   fleet.DutState_Ready,
				Health:     fleet.Health_Unhealthy,
				Dimensions: botDimensions2,
			},
			{
				DutId:      "chromeOS-56",
				DutState:   fleet.DutState_Ready,
				Health:     fleet.Health_Unhealthy,
				Dimensions: botDimensionsDut1,
			},
			{
				DutId:      "chromeOS-78",
				DutState:   fleet.DutState_DutStateInvalid,
				Health:     fleet.Health_Healthy,
				Dimensions: botDimensionsDut1,
			},
			{
				DutId:      "chromeOS-90",
				DutState:   fleet.DutState_Ready,
				Health:     fleet.Health_Healthy,
				Dimensions: botDimensionsDut2,
			},
		}
	)

	tests := []struct {
		desc       string
		botSummary []*fleet.BotSummary
		dutPool    bool
		want       *inventoryReport
	}{
		{
			desc:       "LabCount_test",
			botSummary: bs,
			dutPool:    false,
			want: &inventoryReport{
				labs: []*inventoryCount{
					{
						name:  "name2",
						good:  0,
						bad:   1,
						spare: 0,
					},
					{
						name:  "dutCQ",
						good:  1,
						bad:   1,
						spare: 0,
					},
					{
						name:  "name1",
						good:  2,
						bad:   0,
						spare: 0,
					},
					{
						name:  "dutSUITES",
						good:  1,
						bad:   0,
						spare: 1,
					},
				},
				models: []*inventoryCount{
					{
						name:  "model2",
						good:  0,
						bad:   1,
						spare: 0,
					},
					{
						name:  "model1",
						good:  4,
						bad:   1,
						spare: 1,
					},
				},
				modelsByPool: []*dutPoolCount{
					{
						name: "model1",
						pools: map[inventory.SchedulableLabels_DUTPool]*poolStateCount{
							inventory.SchedulableLabels_DUT_POOL_CQ: {
								ready: 1,
								total: 2,
							},
							inventory.SchedulableLabels_DUT_POOL_SUITES: {
								ready: 1,
								total: 1,
							},
						},
					},
					{
						name:  "model2",
						pools: map[inventory.SchedulableLabels_DUTPool]*poolStateCount{},
					},
				},
			},
		},
		{
			desc:       "DutPoolCount_test",
			botSummary: bs,
			dutPool:    true,
			want: &inventoryReport{
				modelsByPool: []*dutPoolCount{
					{
						name: "model1",
						pools: map[inventory.SchedulableLabels_DUTPool]*poolStateCount{
							inventory.SchedulableLabels_DUT_POOL_CQ: {
								ready: 1,
								total: 2,
							},
							inventory.SchedulableLabels_DUT_POOL_SUITES: {
								ready: 1,
								total: 1,
							},
						},
					},
					{
						name:  "model2",
						pools: map[inventory.SchedulableLabels_DUTPool]*poolStateCount{},
					},
				},
			},
		},
	}
	t.Parallel()
	for _, test := range tests {
		got, want := printInventoryToBuffer(test.want, test.botSummary, test.dutPool)
		if !reflect.DeepEqual(got, want) {
			t.Errorf(`%s returned diff (-got +want): %s`, test.desc, pretty.Compare(got, want))
		}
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

func compileInventoryReportWrapper(bs []*fleet.BotSummary, dutPool bool) *inventoryReport {
	if dutPool {
		return compileInventoryReportByDutPool(bs)
	}
	return compileInventoryReport(bs)
}

func printInventoryReportWrapper(w io.Writer, r *inventoryReport, dutPool bool) error {
	if dutPool {
		return printInventoryByDutPool(w, r)
	}
	return printInventory(w, r)
}

func printInventoryToBuffer(want *inventoryReport, bs []*fleet.BotSummary, dutPool bool) (string, string) {
	got := compileInventoryReportWrapper(bs, dutPool)
	wGot := &bytes.Buffer{}
	wWant := &bytes.Buffer{}
	printInventoryReportWrapper(wGot, got, dutPool)
	printInventoryReportWrapper(wWant, want, dutPool)
	return wGot.String(), wWant.String()
}
