// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"reflect"
	"testing"

	goconfig "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

func TestGetTestType_OSTestType(t *testing.T) {
	req := &api.InternalTestplan{
		SuiteInfo: &api.SuiteInfo{
			SuiteMetadata: &api.SuiteMetadata{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{
							Flag:  "test-type",
							Value: string(common.OSTestType),
						},
					},
				},
			},
		},
	}
	if got := getTestType(req); got != common.OSTestType {
		t.Errorf("getTestType() = %v, want %v", got, common.OSTestType)
	}
}

func TestGetTestType_KernelTestType(t *testing.T) {
	req := &api.InternalTestplan{
		SuiteInfo: &api.SuiteInfo{
			SuiteMetadata: &api.SuiteMetadata{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{
							Flag:  "test-type",
							Value: string(common.KernelTestType),
						},
					},
				},
			},
		},
	}
	if got := getTestType(req); got != common.KernelTestType {
		t.Errorf("getTestType() = %v, want %v", got, common.KernelTestType)
	}
}

func TestGetTestType_DefaultToOS(t *testing.T) {
	reqNoTestTypeArg := &api.InternalTestplan{
		SuiteInfo: &api.SuiteInfo{
			SuiteMetadata: &api.SuiteMetadata{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{
							Flag:  "some-other-flag",
							Value: "some-value",
						},
					},
				},
			},
		},
	}
	if got := getTestType(reqNoTestTypeArg); got != common.OSTestType {
		t.Errorf("getTestType() with no test-type = %v, want %v", got, common.OSTestType)
	}

	reqUnknownTestTypeValue := &api.InternalTestplan{
		SuiteInfo: &api.SuiteInfo{
			SuiteMetadata: &api.SuiteMetadata{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{
							Flag:  "test-type",
							Value: "XYZ",
						},
					},
				},
			},
		},
	}
	if got := getTestType(reqUnknownTestTypeValue); got != common.OSTestType {
		t.Errorf("getTestType() with an unknown test-type value = %v, want %v", got, common.OSTestType)
	}

	reqNoArgs := &api.InternalTestplan{
		SuiteInfo: &api.SuiteInfo{
			SuiteMetadata: &api.SuiteMetadata{
				ExecutionMetadata: &api.ExecutionMetadata{},
			},
		},
	}
	if got := getTestType(reqNoArgs); got != common.OSTestType {
		t.Errorf("getTestType() with no args = %v, want %v", got, common.OSTestType)
	}
}

func TestGetAllSchedulingUnitsFromSuiteMetadata_NotNil(t *testing.T) {
	su1 := &api.SchedulingUnit{}
	su2 := &api.SchedulingUnit{}
	su3 := &api.SchedulingUnit{}
	su4 := &api.SchedulingUnit{}
	su5 := &api.SchedulingUnit{}
	metadata := &api.SuiteMetadata{
		SchedulingUnits: []*api.SchedulingUnit{su1, su2},
		SchedulingUnitOptions: []*api.SchedulingUnitOptions{
			{
				SchedulingUnits: []*api.SchedulingUnit{su3, su4},
			},
			{
				SchedulingUnits: []*api.SchedulingUnit{su5},
			},
		},
	}
	expected := []*api.SchedulingUnit{su1, su2, su3, su4, su5}
	if got := getAllSchedulingUnitsFromSuiteMetadata(metadata); !reflect.DeepEqual(got, expected) {
		t.Errorf("getAllSchedulingUnitsFromSuiteMetadata(%+v) = %+v, want %+v", metadata, got, expected)
	}
}

func TestGetAllSchedulingUnitsFromSuiteMetadata_SchedulingUnitsAreNil(t *testing.T) {
	su := &api.SchedulingUnit{}
	metadata := &api.SuiteMetadata{
		// SchedulingUnits here is unset, and therefore nil.
		SchedulingUnitOptions: []*api.SchedulingUnitOptions{
			// This SchedulingUnitOptions's SchedulingUnits is unset, and therefore nil.
			{},
			{
				SchedulingUnits: []*api.SchedulingUnit{su},
			},
		},
	}
	expected := []*api.SchedulingUnit{su}
	if got := getAllSchedulingUnitsFromSuiteMetadata(metadata); !reflect.DeepEqual(got, expected) {
		t.Errorf("getAllSchedulingUnitsFromSuiteMetadata(%+v) = %+v, want %+v", metadata, got, expected)
	}
}

func TestGetAllSchedulingUnitsFromSuiteMetadata_SchedulingUnitOptionsIsNil(t *testing.T) {
	su := &api.SchedulingUnit{}
	metadata := &api.SuiteMetadata{
		SchedulingUnits: []*api.SchedulingUnit{su},
		// SchedulingUnitOptions is unset, and therefore nil.
	}
	expected := []*api.SchedulingUnit{su}
	if got := getAllSchedulingUnitsFromSuiteMetadata(metadata); !reflect.DeepEqual(got, expected) {
		t.Errorf("getAllSchedulingUnitsFromSuiteMetadata(%+v) = %+v, want %+v", metadata, got, expected)
	}
}

func TestUpdateInstallPathForKernelTest_ok(t *testing.T) {
	originalInstallPath := "android-build/build_explorer/artifacts_list/123456789/brya_device_x86_64/brya-ota-123456789.zip"
	expectedUpdatedInstallPath := "android-build/build_explorer/artifacts_list/987654321/brya-trunk_staging-userdebug/brya-ota-987654321.zip"
	// This request is based on a real example.
	req := &api.InternalTestplan{
		TestCases: []*api.CTPTestCase{
			{
				SchedulingUnitOptions: []*api.SchedulingUnitOptions{
					{
						SchedulingUnits: []*api.SchedulingUnit{
							{
								DynamicUpdateLookupTable: map[string]string{
									"installPath": originalInstallPath,
								},
							},
						},
					},
				},
			},
		},
		SuiteInfo: &api.SuiteInfo{
			SuiteMetadata: &api.SuiteMetadata{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: "test-type", Value: "KERNEL"},
						{Flag: "kernel_build", Value: "123456789"},
						{Flag: "kernel_target", Value: "brya_device_x86_64"},
						{Flag: "build_id", Value: "987654321"},
						{Flag: "build_target", Value: "brya-trunk_staging-userdebug"},
					},
				},
				SchedulingUnitOptions: []*api.SchedulingUnitOptions{
					{
						SchedulingUnits: []*api.SchedulingUnit{
							{
								PrimaryTarget: &api.Target{
									SwarmingDef: &api.SwarmingDefinition{
										ProvisionInfo: []*api.ProvisionInfo{
											{
												InstallRequest: &api.InstallRequest{
													ImagePath: &goconfig.StoragePath{
														Path: originalInstallPath,
													},
												},
											},
										},
									},
									SwReq: &api.LegacySW{
										GcsPath: originalInstallPath,
									},
								},
								DynamicUpdateLookupTable: map[string]string{
									"installPath": originalInstallPath,
								},
							},
						},
					},
				},
			},
		},
	}
	if err := updateInstallPathForKernelTest(req); err != nil {
		t.Fatalf("Error calling updateInstallPathForKernelTest: %+v", err)
	}
	if got := req.GetTestCases()[0].GetSchedulingUnitOptions()[0].GetSchedulingUnits()[0].GetDynamicUpdateLookupTable()["installPath"]; got != expectedUpdatedInstallPath {
		t.Errorf("Unexpected installPath in TestCase's DynamicUpdateLookupTable: got %s, want %s", got, expectedUpdatedInstallPath)
	}
	if got := req.GetSuiteInfo().GetSuiteMetadata().GetSchedulingUnitOptions()[0].GetSchedulingUnits()[0].GetPrimaryTarget().GetSwarmingDef().GetProvisionInfo()[0].GetInstallRequest().GetImagePath().GetPath(); got != expectedUpdatedInstallPath {
		t.Errorf("Unexpected installPath in SuiteMetadata's SwarmingDef: got %s, want %s", got, expectedUpdatedInstallPath)
	}
	if got := req.GetSuiteInfo().GetSuiteMetadata().GetSchedulingUnitOptions()[0].GetSchedulingUnits()[0].GetPrimaryTarget().GetSwReq().GetGcsPath(); got != expectedUpdatedInstallPath {
		t.Errorf("Unexpected installPath in SuiteMetadata's SwReq: got %s, want %s", got, expectedUpdatedInstallPath)
	}
	if got := req.GetSuiteInfo().GetSuiteMetadata().GetSchedulingUnitOptions()[0].GetSchedulingUnits()[0].GetDynamicUpdateLookupTable()["installPath"]; got != expectedUpdatedInstallPath {
		t.Errorf("Unexpected installPath in SuiteMetadata's DynamicUpdateLookupTable: got %s, want %s", got, expectedUpdatedInstallPath)
	}
}
