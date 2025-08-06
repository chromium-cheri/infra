// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/config/go/test/api"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	commonlib "go.chromium.org/infra/cros/cmd/common_lib/common"
)

func createTestFile(dir, filename string, content string) error {
	filePath := filepath.Join(dir, filename)
	return os.WriteFile(filePath, []byte(content), 0644)
}

func createMetadataMessage(name string, tag string) *api.TestCaseMetadata {
	return &api.TestCaseMetadata{
		TestCase: &api.TestCase{
			Id:   &api.TestCase_Id{Value: "tradefed." + name},
			Name: name,
			Tags: []*api.TestCase_Tag{{Value: tag}},
		},
	}
}

func createTestCaseWithTags(tagValues []string) *api.TestCase {
	tags := []*api.TestCase_Tag{}
	for _, t := range tagValues {
		tags = append(tags, &api.TestCase_Tag{Value: t})
	}
	return &api.TestCase{
		Id:   &api.TestCase_Id{Value: "tradefed.TestCase"},
		Name: "TestCase",
		Tags: tags,
	}
}

func TestMoveArtifacts(t *testing.T) {
	t.Parallel()

	ftt.Run("Test moveArtifacts", t, func(t *ftt.Test) {
		tmpDir, err := os.MkdirTemp("", "artifacts")
		assert.Loosely(t, err, should.BeNil)
		defer os.RemoveAll(tmpDir)

		testCases := []struct {
			name            string
			createArtifacts func(testDir string) error
			artifactPattern string
			wantFileExist   []string
		}{
			{
				name: "Move single artifact by name",
				createArtifacts: func(testDir string) error {
					return createTestFile(testDir, "test.log", "test log")
				},
				artifactPattern: filepath.Join(tmpDir, "test.log"),
				wantFileExist:   []string{"test.log"},
			},
			{
				name: "Move single artifact by glob pattern",
				createArtifacts: func(testDir string) error {
					return createTestFile(testDir, "test.log", "test log")
				},
				artifactPattern: filepath.Join(tmpDir, "*"),
				wantFileExist:   []string{"test.log"},
			},
			{
				name: "Move multiple artifacts by glob pattern",
				createArtifacts: func(testDir string) error {
					if err := createTestFile(testDir, "test1.log", "test log"); err != nil {
						return err
					}
					if err := createTestFile(testDir, "test2.xml", "test log"); err != nil {
						return err
					}
					return createTestFile(testDir, "test3.log", "test log")
				},
				artifactPattern: filepath.Join(tmpDir, "*"),
				wantFileExist:   []string{"test1.log", "test2.xml", "test3.log"},
			},
		}

		for _, tc := range testCases {
			ftt.Run(tc.name, t.T, func(t *ftt.Test) {
				resTmpDir, err := os.MkdirTemp("", "results")
				assert.Loosely(t, err, should.BeNil)
				defer os.RemoveAll(resTmpDir)

				assert.Loosely(t, tc.createArtifacts(tmpDir), should.BeNil)

				td := &TradefedDriver{
					logger: log.New(os.Stdout, "", 0),
				}
				td.moveArtifacts(resTmpDir, tc.artifactPattern)

				for _, file := range tc.wantFileExist {
					filePath := filepath.Join(resTmpDir, file)
					_, err := os.Stat(filePath)
					assert.Loosely(t, err, should.BeNil)
				}
			})
		}
	})
}

func TestDetectTestType(t *testing.T) {
	t.Parallel()

	ftt.Run("Test detectTestType", t, func(t *ftt.Test) {
		testCases := []struct {
			name             string
			testCaseMetadata []*api.TestCaseMetadata
			expectedTestType string
		}{
			{
				name: "CTS test type by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("cts.CtsTestCase", ""),
				},
				expectedTestType: "cts",
			},
			{
				name: "CTS test type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("CtsTestCase", "suite:cts"),
				},
				expectedTestType: "cts",
			},
			{
				name: "CTS test type by name and tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("cts.CtsTestCase", "suite:cts"),
				},
				expectedTestType: "cts",
			},
			{
				name: "DTS test type by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("dts.CtsTestCase", ""),
				},
				expectedTestType: "dts",
			},
			{
				name: "DTS test type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("SomeDtsTestCase", "suite:dts"),
				},
				expectedTestType: "dts",
			},
			{
				name: "GTS test type by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("gts.CtsTestCase", ""),
				},
				expectedTestType: "gts",
			},
			{
				name: "GTS test type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("SomeGtsTestCase", "suite:gts"),
				},
				expectedTestType: "gts",
			},
			{
				name: "VTS test type by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("vts.CtsTestCase", ""),
				},
				expectedTestType: "vts",
			},
			{
				name: "VTS test type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("SomeVtsTestCase", "suite:vts"),
				},
				expectedTestType: "vts",
			},
			{
				name: "STS test type by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("sts.CtsTestCase", ""),
				},
				expectedTestType: "sts",
			},
			{
				name: "STS test type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("SomeVtsTestCase", "suite:sts"),
				},
				expectedTestType: "sts",
			},
			{
				name: "APTS test type by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("apts.tool/app-start-cache", ""),
				},
				expectedTestType: "apts",
			},
			{
				name: "APTS test type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("tool/app-start-cache", "suite:apts"),
				},
				expectedTestType: "apts",
			},
			{
				name: "CSuite test type by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("csuite.SomeTestCase", ""),
				},
				expectedTestType: "csuite",
			},
			{
				name: "CSuite test type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("SomeTestCase", "suite:csuite"),
				},
				expectedTestType: "csuite",
			},
			{
				name: "General tests by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("general.GenTestCase", ""),
				},
				expectedTestType: "general",
			},
			{
				name: "General tests type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("SomeTestCase", "suite:general"),
				},
				expectedTestType: "general",
			},
			{
				name: "Custom tests by name",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("custom.CustomTestCase", ""),
				},
				expectedTestType: "custom",
			},
			{
				name: "Custom tests type by tag",
				testCaseMetadata: []*api.TestCaseMetadata{
					createMetadataMessage("SomeTestCase", "suite:custom"),
				},
				expectedTestType: "custom",
			},
		}

		for _, tc := range testCases {
			ftt.Run(tc.name, t.T, func(t *ftt.Test) {
				detectedTestType := detectTestType(tc.testCaseMetadata)
				assert.Loosely(t, detectedTestType, should.Equal(tc.expectedTestType))
			})
		}
	})
}

func TestGetArchFromBoard(t *testing.T) {
	t.Parallel()

	ftt.Run("Test getArchFromBoard", t, func(t *ftt.Test) {
		testCases := []struct {
			name         string
			board        string
			expectedArch string
		}{
			{
				name:         "Empty target",
				board:        "",
				expectedArch: "x86",
			},
			{
				name:         "Brya (x86) target",
				board:        "brya",
				expectedArch: "x86",
			},
			{
				name:         "Corsola (arm) target",
				board:        "corsola",
				expectedArch: "arm",
			},
			{
				name:         "Rauru (arm) target",
				board:        "rauru",
				expectedArch: "arm",
			},
		}

		for _, tc := range testCases {
			ftt.Run(tc.name, t.T, func(t *ftt.Test) {
				detectedArch := getArchFromBoard(tc.board)
				assert.Loosely(t, detectedArch, should.Equal(tc.expectedArch))
			})
		}
	})
}

func TestFormatTestName(t *testing.T) {
	t.Parallel()

	// We store the original function and restore it after the test finishes to avoid side effects.
	originalIsAospTradefed := isAospTradefed
	defer func() {
		isAospTradefed = originalIsAospTradefed
	}()

	ftt.Run("FormatTestName test suite", t, func(t *ftt.Test) {
		testCases := []struct {
			name     string
			input    string
			isAosp   bool
			expected string
		}{
			{
				name:     "Standard test name without spaces",
				input:    "test_case_1",
				isAosp:   false,
				expected: "test_case_1",
			},
			{
				name:     "Standard test name with spaces",
				input:    "test case with spaces",
				isAosp:   false,
				expected: "\"test case with spaces\"",
			},
			{
				name:     "Standard test name with spaces in AOSP environment",
				input:    "test case with spaces",
				isAosp:   true,
				expected: "test case with spaces",
			},
			{
				name:     "Test name with Tradefed prefix",
				input:    "tradefed.cts.test_case_2",
				isAosp:   false,
				expected: "test_case_2",
			},
			{
				name:     "Test name with Tradefed prefix and spaces",
				input:    "tradefed.cts.test case two",
				isAosp:   false,
				expected: "\"test case two\"",
			},
			{
				name:     "Test name with Tradefed prefix and spaces in AOSP environment",
				input:    "tradefed.cts.test case two",
				isAosp:   true,
				expected: "test case two",
			},
			{
				name:     "Test name with unknown suite prefix",
				input:    "unknown.test_case_4",
				isAosp:   false,
				expected: "unknown.test_case_4",
			},
			{
				name:     "Empty input string",
				input:    "",
				isAosp:   false,
				expected: "",
			},
			{
				name:     "Input is only a suite prefix",
				input:    "tradefed.cts.",
				isAosp:   false,
				expected: "",
			},
		}

		for _, tc := range testCases {
			ftt.Run(tc.name, t.T, func(t *ftt.Test) {
				// Set the mock behavior for this specific sub-test.
				isAospTradefed = func() bool {
					return tc.isAosp
				}

				// Call the function under test.
				actual := formatTestName(tc.input)

				// Use truth assertions for a cleaner and more readable check.
				assert.Loosely(t, actual, should.Equal(tc.expected))
			})
		}
	})
}

func TestExtractBuildInfoFromTest(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name            string
		board           string
		tags            []string
		expectedBranch  string
		expectedTarget  string
		expectedBuildID string
	}{
		{
			name:            "Empty metadata",
			board:           "",
			tags:            []string{},
			expectedBranch:  "",
			expectedTarget:  "",
			expectedBuildID: "",
		},
		{
			name:            "1.0 metadata with x86 board",
			board:           "brya",
			tags:            []string{"branch:git_main", "target:target_x86_1", "build_id:12345"},
			expectedBranch:  "git_main",
			expectedTarget:  "target_x86_1",
			expectedBuildID: "12345",
		},
		{
			name:            "1.0 metadata with arm board",
			board:           "corsola",
			tags:            []string{"branch:git_main", "target:target_arm_1", "build_id:12345"},
			expectedBranch:  "git_main",
			expectedTarget:  "target_arm_1",
			expectedBuildID: "12345",
		},
		{
			name:  "1.5 metadata with x86 board",
			board: "brya",
			tags: []string{
				"branch:git_main",
				"target_build=target:target_x86_1,build_id:12345,abi:x86_64",
				"target_build=target:target_arm_1,build_id:54321,abi:arm8_64",
			},
			expectedBranch:  "git_main",
			expectedTarget:  "target_x86_1",
			expectedBuildID: "12345",
		},
		{
			name:  "1.5 metadata with arm board",
			board: "corsola",
			tags: []string{
				"branch:git_main",
				"target_build=target:target_x86_1,build_id:12345,abi:x86_64",
				"target_build=target:target_arm_1,build_id:54321,abi:arm8_64",
			},
			expectedBranch:  "git_main",
			expectedTarget:  "target_arm_1",
			expectedBuildID: "54321",
		},
	}

	ftt.Run("Test extractBuildInfoFromTest", t, func(t *ftt.Test) {
		for _, tc := range testCases {
			ftt.Run(tc.name, t.T, func(t *ftt.Test) {
				testCase := createTestCaseWithTags(tc.tags)
				branch, target, build := extractBuildInfoFromTest(testCase, nil, tc.board)
				assert.Loosely(t, branch, should.Equal(tc.expectedBranch))
				assert.Loosely(t, target, should.Equal(tc.expectedTarget))
				assert.Loosely(t, build, should.Equal(tc.expectedBuildID))
			})
		}
	})
}

func TestAppendSuiteMetadataArgs(t *testing.T) {
	tests := []struct {
		name         string
		suites       []*api.TestSuite
		initialArgs  map[string][]string
		expectedArgs map[string][]string
	}{
		{
			name:         "Nil suites",
			suites:       nil,
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{},
		},
		{
			name:         "Empty suites",
			suites:       []*api.TestSuite{},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{},
		},
		{
			name: "Suite with nil metadata",
			suites: []*api.TestSuite{
				{ExecutionMetadata: nil},
			},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{},
		},
		{
			name: "Suite with no args",
			suites: []*api.TestSuite{
				{ExecutionMetadata: &api.ExecutionMetadata{Args: []*api.Arg{}}},
			},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{},
		},
		{
			name: "Suite with single arg",
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: "value1"},
						},
					},
				},
			},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{"flag1": {"value1"}},
		},
		{
			name: "Suite with multiple args",
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: "value1"},
							{Flag: "flag2", Value: "value2"},
						},
					},
				},
			},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{"flag1": {"value1"}, "flag2": {"value2"}},
		},
		{
			name: "Suite with arg with multiple values",
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: "value1"},
							{Flag: "flag1", Value: "value2"},
						},
					},
				},
			},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{"flag1": {"value1", "value2"}},
		},
		{
			name: "Suite with invalid args",
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: ""},
							{Flag: "", Value: "value2"},
							{Flag: "flag3", Value: "value3"},
						},
					},
				},
			},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{"flag3": {"value3"}},
		},
		{
			name: "Non-empty initial args",
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag2", Value: "value2"},
						},
					},
				},
			},
			initialArgs:  map[string][]string{"flag1": {"value1"}},
			expectedArgs: map[string][]string{"flag1": {"value1"}, "flag2": {"value2"}},
		},
		{
			name: "Multiple suites, only first is used",
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: "value1"},
						},
					},
				},
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag2", Value: "value2"},
						},
					},
				},
			},
			initialArgs:  map[string][]string{},
			expectedArgs: map[string][]string{"flag1": {"value1"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := make(map[string][]string)
			for k, v := range tt.initialArgs {
				args[k] = append([]string(nil), v...)
			}
			args = generateTestArguments(args, nil, tt.suites)
			if !reflect.DeepEqual(args, tt.expectedArgs) {
				t.Errorf("appendSuiteMetadataArgs() for test '%s'\nGOT:  %v\nWANT: %v", tt.name, args, tt.expectedArgs)
			}
		})
	}
}

func TestAppendInvocationDataArgs(t *testing.T) {
	tests := []struct {
		name         string
		dut          *labapi.Dut
		suites       []*api.TestSuite    // Use our mock type for the suites
		initialArgs  map[string][]string // Arguments map before function call
		expectedArgs map[string][]string // Expected arguments map after function call
	}{
		{
			name:         "Nil Request - Should do nothing",
			expectedArgs: map[string][]string{},
		},
		{
			name:         "Empty Request (No DUT, No Test Suites) - Should add nothing",
			suites:       []*api.TestSuite{},
			dut:          &labapi.Dut{},
			expectedArgs: map[string][]string{},
		},
		{
			name:   "Request with Partial DUT Info (Board and Model) - Should add board and model",
			suites: []*api.TestSuite{},
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						Name: "host1",
						DutModel: &labapi.DutModel{
							BuildTarget: "board-a",
							ModelName:   "model-a",
						},
					},
				},
			},
			expectedArgs: map[string][]string{commonlib.InvocationDataFlag: {"board=board-a", "model=model-a"}},
		},
		{
			name:   "Request with Full DUT Info - Should add board, model, and SKU",
			suites: []*api.TestSuite{},
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						Name: "host1",
						DutModel: &labapi.DutModel{
							BuildTarget: "board-b",
							ModelName:   "model-y",
						},
						Sku: "sku-456",
					},
				},
			},
			// Order matters for reflect.DeepEqual, ensure it matches the append order in func
			expectedArgs: map[string][]string{
				commonlib.InvocationDataFlag: {"board=board-b", "model=model-y", "sku=sku-456"},
			},
		},
		{
			name: "Request with Account ID (with value) - Should add account ID",
			dut:  &labapi.Dut{},
			suites: []*api.TestSuite{{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: propAccountID, Value: "11"},
					},
				},
			},
			},
			initialArgs: map[string][]string{},
			expectedArgs: map[string][]string{
				propAccountID:                {"11"},
				commonlib.InvocationDataFlag: {"account_id=11"},
			},
		},
		{
			name: "Request with Account ID (with some string valye) - Should add default account ID, 1",
			dut:  &labapi.Dut{},
			suites: []*api.TestSuite{{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: propAccountID, Value: "${account-id}"},
					},
				},
			}},
			initialArgs: map[string][]string{},
			expectedArgs: map[string][]string{
				propAccountID:                {"${account-id}"},
				commonlib.InvocationDataFlag: {"account_id=1"},
			},
		},
		{
			name: "Request with Full DUT Info and Account ID - Should add all relevant info",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						Name: "host1",
						DutModel: &labapi.DutModel{
							BuildTarget: "board-x",
							ModelName:   "model-y",
						},
						Sku: "sku-z",
					},
				},
			},
			suites: []*api.TestSuite{{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: "some-flag", Value: "3"},
						{Flag: propAccountID, Value: "2"},
					},
				}},
			},
			initialArgs: map[string][]string{},
			expectedArgs: map[string][]string{
				"some-flag":                  {"3"},
				propAccountID:                {"2"},
				commonlib.InvocationDataFlag: {"account_id=2","board=board-x", "model=model-y", "sku=sku-z"},
			},
		},
		{
			name: "Initial args map is not empty - Should append to existing map",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						Name: "host1",
						DutModel: &labapi.DutModel{
							BuildTarget: "board-x",
							ModelName:   "model-y",
						},
						Sku: "sku-z",
					},
				},
			},
			suites: []*api.TestSuite{{
				ExecutionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: propAccountID, Value: "2"},
					},
				},
			}},
			initialArgs: map[string][]string{
				"existing-flag": {"val1", "val2"},
			},
			expectedArgs: map[string][]string{
				"existing-flag":              {"val1", "val2"},
				propAccountID:                {"2"},
				commonlib.InvocationDataFlag: {"account_id=2","board=board-x", "model=model-y", "sku=sku-z"},
			},
		},
		{
			name: "No Account ID in Test Suites - Should not add account ID",
			dut:  nil,
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{{Flag: "someflag", Value: "somevalue"}},
					},
				},
			},
			initialArgs: map[string][]string{},
			expectedArgs: map[string][]string{
				"someflag": {"somevalue"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := make(map[string][]string)
			for k, v := range tt.initialArgs {
				args[k] = append([]string(nil), v...)
			}
			generateTestArguments(args, tt.dut, tt.suites)

			if !cmp.Equal(args, tt.expectedArgs) {
				t.Errorf("generateTestArguments %q\nGOT:  %v\nWANT: %v", tt.name, args, tt.expectedArgs)
			}
		})
	}
}

func TestGenerateTestArguments(t *testing.T) {
	tests := []struct {
		name         string
		dut          *labapi.Dut
		suites       []*api.TestSuite
		expectedArgs map[string][]string
	}{
		{
			name:         "Nil dut and suites",
			dut:          nil,
			suites:       nil,
			expectedArgs: map[string][]string{},
		},
		{
			name:         "Empty dut and suites",
			dut:          &labapi.Dut{},
			suites:       []*api.TestSuite{},
			expectedArgs: map[string][]string{},
		},
		{
			name: "Only DUT info",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						DutModel: &labapi.DutModel{BuildTarget: "board", ModelName: "model"},
						Sku:      "sku",
					},
				},
			},
			suites: nil,
			expectedArgs: map[string][]string{
				commonlib.InvocationDataFlag: {"board=board", "model=model", "sku=sku"},
			},
		},
		{
			name: "Only suite metadata with generic args",
			dut:  nil,
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: "value1"},
							{Flag: "flag2", Value: "value2"},
						},
					},
				},
			},
			expectedArgs: map[string][]string{
				"flag1": {"value1"},
				"flag2": {"value2"},
			},
		},
		{
			name: "Suite with arg with multiple values",
			dut:  nil,
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: "value1"},
							{Flag: "flag1", Value: "value2"},
						},
					},
				},
			},
			expectedArgs: map[string][]string{"flag1": {"value1", "value2"}},
		},
		{
			name: "Only suite metadata with account_id",
			dut:  nil,
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: propAccountID, Value: "123"},
						},
					},
				},
			},
			expectedArgs: map[string][]string{
				propAccountID:                {"123"},
				commonlib.InvocationDataFlag: {"account_id=123"},
			},
		},
		{
			name: "DUT info and suite metadata",
			dut: &labapi.Dut{
				DutType: &labapi.Dut_Chromeos{
					Chromeos: &labapi.Dut_ChromeOS{
						DutModel: &labapi.DutModel{BuildTarget: "board"},
					},
				},
			},
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "flag1", Value: "value1"},
							{Flag: propAccountID, Value: "123"},
						},
					},
				},
			},
			expectedArgs: map[string][]string{
				"flag1":                      {"value1"},
				propAccountID:                {"123"},
				commonlib.InvocationDataFlag: {"account_id=123", "board=board"},
			},
		},
		{
			name: "Suite with invalid args",
			dut:  nil,
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: "", Value: "value1"},
							{Flag: "flag2", Value: ""},
							{Flag: "flag3", Value: "value3"},
						},
					},
				},
			},
			expectedArgs: map[string][]string{
				"flag3": {"value3"},
			},
		},
		{
			name: "Multiple suites uses first",
			dut:  nil,
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{{Flag: "flag1", Value: "value1"}},
					},
				},
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{{Flag: "flag2", Value: "value2"}},
					},
				},
			},
			expectedArgs: map[string][]string{
				"flag1": {"value1"},
			},
		},
		{
			name: "Invalid account_id uses default",
			dut:  nil,
			suites: []*api.TestSuite{
				{
					ExecutionMetadata: &api.ExecutionMetadata{
						Args: []*api.Arg{
							{Flag: propAccountID, Value: "not-a-number"},
						},
					},
				},
			},
			expectedArgs: map[string][]string{
				propAccountID:                {"not-a-number"},
				commonlib.InvocationDataFlag: {"account_id=1"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := generateTestArguments(nil, tt.dut, tt.suites)
			// For invocation data, the order is not guaranteed.
			if invData, ok := args[commonlib.InvocationDataFlag]; ok {
				sort.Strings(invData)
			}
			if expInvData, ok := tt.expectedArgs[commonlib.InvocationDataFlag]; ok {
				sort.Strings(expInvData)
			}

			if !reflect.DeepEqual(args, tt.expectedArgs) {
				t.Errorf("generateTestArguments() for test '%s'\nGOT:  %v\nWANT: %v", tt.name, args, tt.expectedArgs)
			}
		})
	}
}

func TestExtractCsuitePackageInfo(t *testing.T) {
	t.Parallel()

	packagesFlag := "driverArg:packages"
	packagesFileFlag := "driverArg:packages-file"

	ftt.Run("Test extractCsuitePackageInfo", t, func(t *ftt.Test) {
		logger := log.New(io.Discard, "", 0)
		testCases := []struct {
			name              string
			executionMetadata *api.ExecutionMetadata
			expectedArgs      []string
		}{
			{
				name: "Csuite empty metadata (default)",
				executionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{},
				},
				expectedArgs: []string{"--packages-file=" + defaultCSuitePackagesFile},
			},
			{
				name: "Csuite single package",
				executionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: packagesFlag, Value: "com.example"},
					},
				},
				expectedArgs: []string{"--package=com.example"},
			},
			{
				name: "Csuite multiple packages",
				executionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: packagesFlag, Value: "com.example1,com.example2"},
					},
				},
				expectedArgs: []string{"--package=com.example1", "--package=com.example2"},
			},
			{
				name: "Csuite packages file",
				executionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: packagesFileFlag, Value: "/a/b/c/packages.txt"},
					},
				},
				expectedArgs: []string{"--packages-file=/a/b/c/packages.txt"},
			},
			{
				name: "Csuite both packages and packages file specified",
				executionMetadata: &api.ExecutionMetadata{
					Args: []*api.Arg{
						{Flag: packagesFlag, Value: "com.example"},
						{Flag: packagesFileFlag, Value: "/a/b/c/packages.txt"},
					},
				},
				expectedArgs: []string{"--package=com.example"},
			},
		}

		for _, tc := range testCases {
			ftt.Run(tc.name, t.T, func(t *ftt.Test) {
				actualArgs := extractCsuitePackageInfo(logger, tc.executionMetadata)
				assert.Loosely(t, actualArgs, should.Match(tc.expectedArgs))
			})
		}
	})
}
