// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package migrator

import (
	"context"
	"testing"

	ufspb "infra/unifiedfleet/api/v1/models"
	chromeosLab "infra/unifiedfleet/api/v1/models/chromeos/lab"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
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
