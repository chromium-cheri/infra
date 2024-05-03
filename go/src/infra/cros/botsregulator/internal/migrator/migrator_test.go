// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package migrator

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	ufspb "infra/unifiedfleet/api/v1/models"
	chromeosLab "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

func TestReconciliateMachines(t *testing.T) {
	t.Parallel()
	m := &migrator{}
	// Allows flattening a map to a slice and sort it.
	trans := cmpopts.SortMaps(func(a, b *mergedMachine) bool {
		return a.lseID < b.lseID
	})
	t.Run("Happy path", func(t *testing.T) {
		t.Parallel()
		mcs := []*ufspb.Machine{
			{
				Name: "machines/machine-1",
				Device: &ufspb.Machine_ChromeosMachine{
					ChromeosMachine: &ufspb.ChromeOSMachine{
						BuildTarget: "board-1",
						Model:       "model-1",
					},
				},
			},
			{
				Name: "machines/machine-2",
				Device: &ufspb.Machine_ChromeosMachine{
					ChromeosMachine: &ufspb.ChromeOSMachine{
						BuildTarget: "board-1",
						Model:       "model-1",
					},
				},
			},
			{
				Name: "machines/machine-3",
				Device: &ufspb.Machine_ChromeosMachine{
					ChromeosMachine: &ufspb.ChromeOSMachine{
						BuildTarget: "board-1",
						Model:       "model-1",
					},
				},
			},
		}
		clses := []*ufspb.MachineLSE{
			{
				Name: "machineLSEs/dut-1",
				Machines: []string{
					"machine-1",
				},
				Lse: &ufspb.MachineLSE_ChromeosMachineLse{
					ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
						ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
							DeviceLse: &ufspb.ChromeOSDeviceLSE{
								Device: &ufspb.ChromeOSDeviceLSE_Dut{
									Dut: &chromeosLab.DeviceUnderTest{
										Hive: "cloudbots",
									},
								},
							},
						},
					},
				},
			},
			{
				Name: "machineLSEs/dut-2",
				Machines: []string{
					"machine-2",
				},
				Lse: &ufspb.MachineLSE_ChromeosMachineLse{
					ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
						ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
							DeviceLse: &ufspb.ChromeOSDeviceLSE{
								Device: &ufspb.ChromeOSDeviceLSE_Dut{
									Dut: &chromeosLab.DeviceUnderTest{
										Hive: "cloudbots",
									},
								},
							},
						},
					},
				},
			},
		}
		slses := []*ufspb.MachineLSE{
			{
				Name: "machineLSEs/dut-3",
				Machines: []string{
					"machine-3",
				},
				Lse: &ufspb.MachineLSE_ChromeosMachineLse{
					ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
						ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
							DeviceLse: &ufspb.ChromeOSDeviceLSE{
								Device: &ufspb.ChromeOSDeviceLSE_Dut{
									Dut: &chromeosLab.DeviceUnderTest{
										Hive: "e",
									},
								},
							},
						},
					},
				},
			},
		}
		got, err := m.ReconciliateMachines(context.Background(), mcs, clses, slses)
		if err != nil {
			t.Fatalf("should not error: %v", err)
		}
		want := map[string]*mergedMachine{
			"machine-1": {
				board:     "board-1",
				model:     "model-1",
				machineID: "machine-1",
				lseID:     "dut-1",
				hive:      "cloudbots",
			},
			"machine-2": {
				board:     "board-1",
				model:     "model-1",
				machineID: "machine-2",
				lseID:     "dut-2",
				hive:      "cloudbots",
			},
			"machine-3": {
				board:     "board-1",
				model:     "model-1",
				machineID: "machine-3",
				lseID:     "dut-3",
				hive:      "e",
			},
		}
		if diff := cmp.Diff(want, got, trans, cmp.AllowUnexported(mergedMachine{})); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestComputeBoardToModelsToMachines(t *testing.T) {
	t.Parallel()
	m := &migrator{}
	// Allows flattening a map to a slice and sort it.
	trans := cmpopts.SortMaps(func(a, b *mergedMachine) bool {
		return a.lseID < b.lseID
	})
	// Sort string slices before being compared.
	strans := cmpopts.SortSlices(func(a, b string) bool {
		return a < b
	})
	t.Run("Happy path", func(t *testing.T) {
		t.Parallel()
		mms := map[string]*mergedMachine{
			"machine-1": {
				board:     "board-1",
				model:     "model-1",
				machineID: "machine-1",
				lseID:     "dut-1",
				hive:      "cloudbots",
			},
			"machine-2": {
				board:     "board-1",
				model:     "model-1",
				machineID: "machine-2",
				lseID:     "dut-2",
				hive:      "cloudbots",
			},
			"machine-3": {
				board:     "board-1",
				model:     "model-1",
				machineID: "machine-3",
				lseID:     "dut-3",
				hive:      "e",
			},
			"machine-4": {
				board:     "board-1",
				model:     "model-2",
				machineID: "machine-4",
				lseID:     "dut-4",
				hive:      "cloudbots",
			},
			"machine-5": {
				board:     "board-2",
				model:     "model-1",
				machineID: "machine-5",
				lseID:     "dut-5",
				hive:      "cloudbots",
			},
			"machine-6": {
				board:     "board-2",
				model:     "model-1",
				machineID: "machine-6",
				lseID:     "dut-6",
				hive:      "e",
			},
			"machine-7": {
				board:     "board-1",
				model:     "model-1",
				machineID: "machine-7",
				lseID:     "dut-7",
				hive:      "cloudbots",
			},
		}
		cs := &configSearchable{
			overrideDUTs: map[string]struct{}{
				"dut-7": {},
			},
		}
		got := m.ComputeBoardToModelsToState(context.Background(), cs, mms)
		want := boardToModelsToState{
			"board-1": map[string]*migrationState{
				"model-1": {
					Cloudbots: []string{
						"dut-1",
						"dut-2",
					},
					Drone: []string{
						"dut-3",
					},
				},
				"model-2": {
					Cloudbots: []string{
						"dut-4",
					},
				},
			},
			"board-2": map[string]*migrationState{
				"model-1": {
					Cloudbots: []string{
						"dut-5",
					},
					Drone: []string{
						"dut-6",
					},
				},
			},
		}
		if diff := cmp.Diff(want, got, trans, strans); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})
}

func TestComputeModelState(t *testing.T) {
	t.Parallel()

	cases := []struct {
		amount       int32
		currentState *migrationState
		want         *migrationState
	}{
		{
			amount: 1,
			currentState: &migrationState{
				Cloudbots: []string{
					"dut-1",
					"dut-2",
				},
				Drone: []string{
					"dut-3",
					"dut-4",
				},
			},
			want: &migrationState{
				Drone: []string{
					"dut-1",
				},
			},
		},
		{
			amount: 100,
			currentState: &migrationState{
				Drone: []string{
					"dut-1",
					"dut-2",
					"dut-3",
					"dut-4",
				},
			},
			want: &migrationState{
				Cloudbots: []string{
					"dut-1",
					"dut-2",
					"dut-3",
					"dut-4",
				},
			},
		},
		{
			amount: 0,
			currentState: &migrationState{
				Cloudbots: []string{
					"dut-1",
					"dut-2",
				},
				Drone: []string{
					"dut-3",
					"dut-4",
				},
			},
			want: &migrationState{
				Drone: []string{
					"dut-1",
					"dut-2",
				},
			},
		},
		{
			amount: 70,
			currentState: &migrationState{
				Cloudbots: []string{
					"dut-1",
					"dut-2",
					"dut-5",
					"dut-6",
				},
				Drone: []string{
					"dut-3",
					"dut-4",
					"dut-7",
					"dut-8",
					"dut-9",
					"dut-10",
				},
			},
			want: &migrationState{
				Cloudbots: []string{
					"dut-3",
					"dut-4",
					"dut-7",
				},
			},
		},
	}
	for _, c := range cases {
		// Loop closure.
		c := c
		t.Run(fmt.Sprintf("case: %d", c.amount), func(t *testing.T) {
			t.Parallel()
			got := &migrationState{}
			computeNextModelState(context.Background(), "model for log only", c.amount, c.currentState, got)
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestComputeNextMigrationSate(t *testing.T) {
	t.Parallel()
	m := &migrator{}
	// Sort string slices before being compared.
	trans := cmpopts.SortSlices(func(a, b string) bool {
		return a < b
	})

	t.Run("Happy path", func(t *testing.T) {
		bms := boardToModelsToState{
			"board-1": map[string]*migrationState{
				"model-1": {
					Cloudbots: []string{
						"dut-1",
						"dut-2",
					},
					Drone: []string{
						"dut-3",
					},
				},
				"model-2": {
					Cloudbots: []string{
						"dut-41",
						"dut-42",
						"dut-43",
						"dut-44",
						"dut-45",
						"dut-46",
						"dut-47",
						"dut-48",
						"dut-49",
						"dut-50",
					},
				},
			},
			"board-2": map[string]*migrationState{
				"model-4": {
					Cloudbots: []string{
						"dut-61",
						"dut-62",
						"dut-63",
						"dut-64",
					},
					Drone: []string{
						"dut-65",
					},
				},
				"model-5": {
					Cloudbots: []string{
						"dut-70",
					},
					Drone: []string{
						"dut-71",
						"dut-72",
						"dut-73",
						"dut-74",
						"dut-75",
						"dut-76",
						"dut-77",
						"dut-78",
					},
				},
			},
			"board-3": map[string]*migrationState{
				"model-3": {
					Cloudbots: []string{
						"dut-51",
						"dut-52",
						"dut-53",
						"dut-54",
						"dut-55",
						"dut-56",
					},
					Drone: []string{
						"dut-57",
						"dut-58",
						"dut-59",
						"dut-60",
					},
				},
				"model-6": {
					Cloudbots: []string{
						"dut-81",
						"dut-82",
						"dut-83",
						"dut-84",
						"dut-85",
						"dut-86",
					},
					Drone: []string{
						"dut-87",
						"dut-88",
						"dut-89",
						"dut-90",
					},
				},
			},
		}
		cs := &configSearchable{
			generalPercentage: 1,
			lowRiskPercentage: 50,
			overrideLowRisks: map[string]struct{}{
				"model-1": {},
				"model-2": {},
			},
			// computeNextMigrationSate does not filter out overrideDUTs.
			// The filtering happens earlier.
			overrideDUTs: map[string]struct{}{
				"dut-74": {},
				"dut-75": {},
			},
			overrideBoards: map[string]int32{
				"board-2": 90,
			},
			overrideModels: boardToModelsToPercentage{
				"board-1": map[string]int32{
					"model-1": 0,
				},
				"board-3": map[string]int32{
					"model-3": 58,
				},
			},
		}
		got := m.ComputeNextMigrationState(context.Background(), bms, cs)
		want := &migrationState{
			Cloudbots: []string{
				"dut-65",
				"dut-71",
				"dut-72",
				"dut-73",
				"dut-74",
				"dut-75",
				"dut-76",
				"dut-77",
				"dut-78",
			},
			Drone: []string{
				"dut-1",
				"dut-2",
				"dut-41",
				"dut-42",
				"dut-43",
				"dut-44",
				"dut-45",
				"dut-81",
				"dut-82",
				"dut-83",
				"dut-84",
				"dut-85",
			},
		}
		if diff := cmp.Diff(want, got, trans); diff != "" {
			t.Errorf("mismatch (-want +got):\n%s", diff)
		}
	})
}
