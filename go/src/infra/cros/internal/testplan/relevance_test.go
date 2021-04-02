package testplan

import (
	"infra/tools/dirmd"
	dirmdpb "infra/tools/dirmd/proto"
	"infra/tools/dirmd/proto/chromeos"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/chromiumos/config/go/test/plan"
	"google.golang.org/protobuf/testing/protocmp"
)

func buildMapping(dirToSourceTestPlans map[string][]*plan.SourceTestPlan) *dirmd.Mapping {
	mapping := dirmd.NewMapping(len(dirToSourceTestPlans))
	for dir, plans := range dirToSourceTestPlans {
		mapping.Dirs[dir] = &dirmdpb.Metadata{
			Chromeos: &chromeos.ChromeOS{
				Cq: &chromeos.ChromeOS_CQ{
					SourceTestPlans: plans,
				},
			},
		}
	}

	return mapping
}

func TestRelevantSourceTestPlans(t *testing.T) {
	hwKernelPlan := func() *plan.SourceTestPlan {
		return &plan.SourceTestPlan{
			EnabledTestEnvironments: []plan.SourceTestPlan_TestEnvironment{
				plan.SourceTestPlan_HARDWARE,
			},
			KernelVersions: &plan.SourceTestPlan_KernelVersions{},
		}
	}

	vmKernelPlan := func() *plan.SourceTestPlan {
		return &plan.SourceTestPlan{
			EnabledTestEnvironments: []plan.SourceTestPlan_TestEnvironment{
				plan.SourceTestPlan_VIRTUAL,
			},
			KernelVersions: &plan.SourceTestPlan_KernelVersions{},
		}
	}

	vmSocPlan := func() *plan.SourceTestPlan {
		return &plan.SourceTestPlan{
			EnabledTestEnvironments: []plan.SourceTestPlan_TestEnvironment{
				plan.SourceTestPlan_VIRTUAL,
			},
			SocFamilies: &plan.SourceTestPlan_SocFamilies{},
		}
	}

	onlyCPlan := func() *plan.SourceTestPlan {
		return &plan.SourceTestPlan{
			EnabledTestEnvironments: []plan.SourceTestPlan_TestEnvironment{
				plan.SourceTestPlan_VIRTUAL,
			},
			SocFamilies: &plan.SourceTestPlan_SocFamilies{},
			PathRegexps: []string{`.*\.c`, `.*\.h`},
		}
	}

	onlyPyPlan := func() *plan.SourceTestPlan {
		return &plan.SourceTestPlan{
			EnabledTestEnvironments: []plan.SourceTestPlan_TestEnvironment{
				plan.SourceTestPlan_HARDWARE,
			},
			SocFamilies: &plan.SourceTestPlan_SocFamilies{},
			PathRegexps: []string{`.*\.py`},
		}
	}

	noDocsPlan := func() *plan.SourceTestPlan {
		return &plan.SourceTestPlan{
			EnabledTestEnvironments: []plan.SourceTestPlan_TestEnvironment{
				plan.SourceTestPlan_VIRTUAL,
			},
			SocFamilies:        &plan.SourceTestPlan_SocFamilies{},
			PathRegexpExcludes: []string{`.*\.md`, `.*/README`},
		}
	}

	tests := []struct {
		name               string
		projectMappingInfo *projectMappingInfo
		expected           []*plan.SourceTestPlan
	}{
		{
			name: "no path regexps",
			projectMappingInfo: &projectMappingInfo{
				Mapping: buildMapping(map[string][]*plan.SourceTestPlan{
					"otherdir/utils": {hwKernelPlan()},
					"a":              {vmKernelPlan()},
					"a/b":            {vmSocPlan()},
				}),
				AffectedFiles: []string{
					// Both files under a/b match vmSocPlan. Plans are deduped
					// in the output.
					"a/b/test1.txt",
					"a/b/test2.txt",
					// Files under a/d match vmKernelPlan.
					"a/d/test.txt",
					// Files under c match no plans.
					"c/test.txt",
				},
			},
			expected: []*plan.SourceTestPlan{vmSocPlan(), vmKernelPlan()},
		},
		{
			name: "path regexps",
			projectMappingInfo: &projectMappingInfo{
				Mapping: buildMapping(map[string][]*plan.SourceTestPlan{
					"a/b": {onlyCPlan(), onlyPyPlan()},
				}),
				AffectedFiles: []string{
					"a/b/test1.c", "a/b/test1.h",
				},
			},
			expected: []*plan.SourceTestPlan{onlyCPlan()},
		},
		{
			name: "path regexps exclude",
			projectMappingInfo: &projectMappingInfo{
				Mapping: buildMapping(map[string][]*plan.SourceTestPlan{
					"a/b": {vmSocPlan(), noDocsPlan()},
				}),
				AffectedFiles: []string{
					"a/b/c/CONTRIBUTING.md", "a/b/README",
				},
			},
			expected: []*plan.SourceTestPlan{vmSocPlan()},
		},
		{
			name: "root metadata",
			projectMappingInfo: &projectMappingInfo{
				Mapping: buildMapping(map[string][]*plan.SourceTestPlan{
					"a/b": {vmSocPlan()},
					".":   {hwKernelPlan()},
				}),
				AffectedFiles: []string{
					"otherdir/test.txt",
				},
			},
			expected: []*plan.SourceTestPlan{hwKernelPlan()},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			plans, err := relevantSourceTestPlans(test.projectMappingInfo)
			if err != nil {
				t.Fatalf("relevantSourceTestPlans(%v) failed: %s", test.projectMappingInfo, err)
			}

			if len(plans) != len(test.expected) {
				t.Fatalf("relevantSourceTestPlans(%v) returned %d plans, expected %d", test.projectMappingInfo, len(plans), len(test.expected))
			}

			for i, stp := range plans {
				if diff := cmp.Diff(test.expected[i], stp, protocmp.Transform()); diff != "" {
					t.Errorf("relevantSourceTestPlans(%v) returned unexpected diff on plan at index %d (-want +got):\n%s", test.projectMappingInfo, i, diff)
				}
			}
		})
	}
}

func TestRelevantSourceTestPlansErrors(t *testing.T) {
	tests := []struct {
		name               string
		projectMappingInfo *projectMappingInfo
	}{
		{
			name: "bad path regexps",
			projectMappingInfo: &projectMappingInfo{

				Mapping: buildMapping(map[string][]*plan.SourceTestPlan{
					"a/b": {
						{
							PathRegexps: []string{`okre`, `*badre`},
						},
					},
				}),
				AffectedFiles: []string{"a/b/test.txt"},
			},
		},
		{
			name: "bad path regexps exclude",
			projectMappingInfo: &projectMappingInfo{

				Mapping: buildMapping(map[string][]*plan.SourceTestPlan{
					"a/b": {
						{
							PathRegexpExcludes: []string{`okre`, `*badre`},
						},
					},
				}),
				AffectedFiles: []string{"a/b/test.txt"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := relevantSourceTestPlans(test.projectMappingInfo); err == nil {
				t.Errorf("relevantSourceTestPlans(%v) succeeded for bad input, want err", test.projectMappingInfo)
			}
		})

	}
}
