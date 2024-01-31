// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common_builders

import (
	"fmt"
	"slices"
	"strings"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
)

const (
	LABEL_POOL = "label-pool"

	CHROMEOS_BUILD            = "chromeos_build"
	CHROMEOS_BUILD_GCS_BUCKET = "chromeos_build_gcs_bucket"
	RO_FIRMWARE_BUILD         = "ro_firmware_build"
	RW_FIRMWARE_BUILD         = "rw_firmware_build"
	LACROS_GCS_PATH           = "lacros_gcs_path"
	ANDROID_IMAGE_VERSION     = "android_image_version"
	GMS_CORE_PACKAGE          = "gms_core_package"
)

// buildCTPRequest converts a v1 ctp request into a v2 CTPRequest.
func buildCTPRequest(v1 *test_platform.Request) *testapi.CTPRequest {
	return &testapi.CTPRequest{
		SuiteRequest:    buildSuiteRequest(v1),
		ScheduleTargets: buildScheduleTargets(v1),
	}
}

// buildSuiteRequest converts a v1 ctp request into a SuiteRequest.
func buildSuiteRequest(v1 *test_platform.Request) *testapi.SuiteRequest {
	return &testapi.SuiteRequest{
		SuiteRequest: &testapi.SuiteRequest_TestSuite{
			TestSuite: buildTestSuite(v1),
		},
	}
}

// buildTestSuite parses through the available options for
// setting up a test suite. This code follows the ctpv1
// method `_ctr_test_suite` which converts a test plan
// into a TestSuite object.
func buildTestSuite(v1 *test_platform.Request) *testapi.TestSuite {
	testplan := v1.TestPlan
	testSuite := &testapi.TestSuite{
		TotalShards:       testplan.TotalShards,
		ExecutionMetadata: buildTestArgs(v1),
	}
	if len(testplan.GetSuite()) > 0 {
		testSuite.Name = testplan.GetSuite()[0].GetName()
	}

	if testplan.Test != nil && len(testplan.Test) > 0 {
		testCaseIds := []*testapi.TestCase_Id{}
		for _, _test := range testplan.Test {
			switch test := _test.GetHarness().(type) {
			case *test_platform.Request_Test_Autotest_:
				testCaseIds = append(testCaseIds, &testapi.TestCase_Id{
					Value: test.Autotest.Name,
				})
			}
		}
		testSuite.Spec = &testapi.TestSuite_TestCaseIds{
			TestCaseIds: &testapi.TestCaseIdList{
				TestCaseIds: testCaseIds,
			},
		}
	} else if testplan.TagCriteria != nil &&
		(testplan.TagCriteria.TagExcludes != nil ||
			testplan.TagCriteria.Tags != nil ||
			testplan.TagCriteria.TestNameExcludes != nil ||
			testplan.TagCriteria.TestNames != nil) {
		testSuite.Spec = &testapi.TestSuite_TestCaseTagCriteria_{
			TestCaseTagCriteria: testplan.TagCriteria,
		}
	} else {
		tags := []string{}
		for _, suite := range testplan.GetSuite() {
			tags = append(tags, fmt.Sprintf("suite:%s", suite.GetName()))
		}
		testSuite.Spec = &testapi.TestSuite_TestCaseTagCriteria_{
			TestCaseTagCriteria: &testapi.TestSuite_TestCaseTagCriteria{
				Tags: tags,
			},
		}
	}

	return testSuite
}

// buildTestArgs parses through the available test args
// followings ctpv1's golang method `testargsforCft`.
func buildTestArgs(v1 *test_platform.Request) *testapi.ExecutionMetadata {
	testplan := v1.TestPlan
	testArgs := ""
	if testplan.Test != nil && len(testplan.Test) > 0 {
		testArgs = testplan.GetTest()[0].GetAutotest().GetTestArgs()
	} else if testplan.Suite != nil && len(testplan.Suite) > 0 {
		testArgs = testplan.GetSuite()[0].GetTestArgs()
	}

	// Test args will be a ` ` and `=` deliminated string such as:
	// "foo=bar zoo=mar"
	// Users are responsible for clean args.
	args := []*testapi.Arg{}
	for _, kv := range strings.Split(testArgs, " ") {
		parts := strings.Split(kv, "=")
		if len(parts) != 2 {
			fmt.Println("kv unpack expected 2 values, got ", len(parts))
			continue
		}
		args = append(args, &testapi.Arg{
			Flag:  parts[0],
			Value: parts[1],
		})
	}

	globalTestArgs := v1.GetParams().GetDecorations().GetTestArgs()
	for k, v := range globalTestArgs {
		if k == "resultdb_settings" {
			continue
		}
		args = append(args, &testapi.Arg{
			Flag:  k,
			Value: v,
		})
	}

	return &testapi.ExecutionMetadata{
		Args: args,
	}
}

// buildScheduleTargets converts the v1 primary and
// secondary devices into v2 target objects.
func buildScheduleTargets(v1 *test_platform.Request) []*testapi.ScheduleTargets {
	pool := getSchedulingPool(v1)
	targets := []*testapi.Targets{
		buildTarget(
			v1.GetParams().GetSoftwareAttributes(),
			v1.GetParams().GetHardwareAttributes(),
			v1.GetParams().GetSoftwareDependencies(),
			pool),
	}
	for _, secondary := range v1.GetParams().GetSecondaryDevices() {
		targets = append(targets,
			buildTarget(
				secondary.GetSoftwareAttributes(),
				secondary.GetHardwareAttributes(),
				secondary.GetSoftwareDependencies(),
				pool))
	}
	return []*testapi.ScheduleTargets{
		{
			Targets: targets,
		},
	}
}

// buildTarget converts v1 software/hardware attributes
// and software dependencies into a v2 target object.
func buildTarget(
	softwareAttributes *test_platform.Request_Params_SoftwareAttributes,
	hardwareAttributes *test_platform.Request_Params_HardwareAttributes,
	softwareDeps []*test_platform.Request_Params_SoftwareDependency,
	pool string) *testapi.Targets {

	return &testapi.Targets{
		HwTarget: &testapi.HWTarget{
			Target: &testapi.HWTarget_LegacyHw{
				LegacyHw: &testapi.LegacyHW{
					Board: softwareAttributes.GetBuildTarget().GetName(),
					Model: hardwareAttributes.GetModel(),
					Pool:  pool,
				},
			},
		},
		SwTargets: []*testapi.SWTarget{
			{
				SwTarget: &testapi.SWTarget_LegacySw{
					LegacySw: &testapi.LegacySW{
						Build:     getBuildType(softwareDeps),
						GcsPath:   getImageGcsPath(softwareDeps),
						KeyValues: mapSoftwareDeps(softwareDeps),
					},
				},
			},
		},
	}
}

// mapSoftwareDeps converts each software dependency
// into a corresponding key value pair.
func mapSoftwareDeps(softwareDeps []*test_platform.Request_Params_SoftwareDependency) []*testapi.KeyValue {
	m := map[string]string{}
	for _, _dep := range softwareDeps {
		switch dep := _dep.GetDep().(type) {
		case *test_platform.Request_Params_SoftwareDependency_ChromeosBuild:
			m[CHROMEOS_BUILD] = dep.ChromeosBuild
		case *test_platform.Request_Params_SoftwareDependency_ChromeosBuildGcsBucket:
			m[CHROMEOS_BUILD_GCS_BUCKET] = dep.ChromeosBuildGcsBucket
		case *test_platform.Request_Params_SoftwareDependency_RoFirmwareBuild:
			m[RO_FIRMWARE_BUILD] = dep.RoFirmwareBuild
		case *test_platform.Request_Params_SoftwareDependency_RwFirmwareBuild:
			m[RW_FIRMWARE_BUILD] = dep.RwFirmwareBuild
		case *test_platform.Request_Params_SoftwareDependency_LacrosGcsPath:
			m[LACROS_GCS_PATH] = dep.LacrosGcsPath
		case *test_platform.Request_Params_SoftwareDependency_AndroidImageVersion:
			m[ANDROID_IMAGE_VERSION] = dep.AndroidImageVersion
		case *test_platform.Request_Params_SoftwareDependency_GmsCorePackage:
			m[GMS_CORE_PACKAGE] = dep.GmsCorePackage
		}
	}

	keyValues := []*testapi.KeyValue{}
	for k, v := range m {
		keyValues = append(keyValues, &testapi.KeyValue{
			Key:   k,
			Value: v,
		})
	}
	return keyValues
}

// getSchedulingPool parses the v1 request tags for the label-pool.
func getSchedulingPool(v1 *test_platform.Request) string {
	return getTag(v1.GetParams().GetDecorations().GetTags(), LABEL_POOL)
}

// getBuildType parses the software dependency's ChromeosBuild
// into the build type by taking the last part after removing postfixes.
func getBuildType(softwareDeps []*test_platform.Request_Params_SoftwareDependency) string {
	for _, _dep := range softwareDeps {
		switch dep := _dep.GetDep().(type) {
		case *test_platform.Request_Params_SoftwareDependency_ChromeosBuild:
			chromeosBuildLeft := strings.Split(dep.ChromeosBuild, "/")[0]
			chromeosBuildParts := strings.Split(chromeosBuildLeft, "-")
			// Strip post-fixes.
			if slices.Contains([]string{"main"}, chromeosBuildParts[len(chromeosBuildParts)-1]) {
				chromeosBuildParts = chromeosBuildParts[:len(chromeosBuildParts)-1]
			}
			return chromeosBuildParts[len(chromeosBuildParts)-1]
		}
	}
	return ""
}

// getImageGcsPath parses through the software dependencies
// to build out the gcs image path for this request.
func getImageGcsPath(softwareDeps []*test_platform.Request_Params_SoftwareDependency) string {
	chromeos_build := ""
	chromeos_build_gcs_bucket := ""
	for _, _dep := range softwareDeps {
		switch dep := _dep.GetDep().(type) {
		case *test_platform.Request_Params_SoftwareDependency_ChromeosBuild:
			chromeos_build = dep.ChromeosBuild
		case *test_platform.Request_Params_SoftwareDependency_ChromeosBuildGcsBucket:
			chromeos_build_gcs_bucket = dep.ChromeosBuildGcsBucket
		case *test_platform.Request_Params_SoftwareDependency_LacrosGcsPath:
			return dep.LacrosGcsPath
		}
	}
	if chromeos_build != "" && chromeos_build_gcs_bucket != "" {
		return fmt.Sprintf("gs://%s/%s", chromeos_build_gcs_bucket, chromeos_build)
	}
	return ""
}

// getTag parses a list of tags in the format of "k:v".
func getTag(tags []string, targetTag string) string {
	for _, tag := range tags {
		splitTag := strings.Split(tag, ":")
		if len(splitTag) == 2 && splitTag[0] == targetTag {
			return splitTag[1]
		}
	}
	return ""
}
