package config

import (
	"strings"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	configpb "infra/appengine/weetbix/internal/config/proto"
	pb "infra/appengine/weetbix/proto/v1"
)

// Creates a dummy project with the given key as the project key.
func createDummyProjectWithKey(key string) *pb.Project {
	return &pb.Project{
		DisplayName: strings.Title(key),
	}
}

// Creates a dummy Monorail project with default values and a key.
func createDummyMonorailProjectWithKey(key string) *configpb.MonorailProject {
	return &configpb.MonorailProject{
		Project:         key,
		PriorityFieldId: 10,
		Priorities: []*configpb.MonorailPriority{
			{
				Priority: "0",
				Threshold: &configpb.ImpactThreshold{
					TestResultsFailed: &configpb.MetricThreshold{
						OneDay: proto.Int64(1500),
					},
				},
			},
			{
				Priority: "1",
				Threshold: &configpb.ImpactThreshold{
					TestResultsFailed: &configpb.MetricThreshold{
						OneDay: proto.Int64(500),
					},
				},
			},
		},
	}
}

// Creates a dummy impact threshold config
func createDummyImpactThreshold() *configpb.ImpactThreshold {
	return &configpb.ImpactThreshold{
		TestResultsFailed: &configpb.MetricThreshold{
			OneDay: proto.Int64(1000),
		},
	}
}

// Creates a dummy Clustering config with default values.
func createDummyClustering() *configpb.Clustering {
	return &configpb.Clustering{
		TestNameRules: []*configpb.TestNameClusteringRule{
			{
				Name:         "Google Test (Value-parameterized)",
				Pattern:      `^ninja:(?P<target>[\w/]+:\w+)/` + `(\w+/)?(?P<suite>\w+)\.(?P<case>\w+)/\w+$`,
				LikeTemplate: `ninja:${target}/%${suite}.${case}%`,
			},
			{
				Name:         "Google Test (Type-parameterized)",
				Pattern:      `^ninja:(?P<target>[\w/]+:\w+)/` + `(\w+/)?(?P<suite>\w+)/\w+\.(?P<case>\w+)$`,
				LikeTemplate: `ninja:${target}/%${suite}/%.${case}`,
			},
		},
	}
}

// Creates a dummy realms config slice with the specified key as the dataset key.
func createDummyRealmsWithKey(key string) []*configpb.RealmConfig {
	return []*configpb.RealmConfig{
		{
			Name: "ci",
			TestVariantAnalysis: &configpb.TestVariantAnalysisConfig{
				UpdateTestVariantTask: &configpb.UpdateTestVariantTask{
					UpdateTestVariantTaskInterval:   durationpb.New(time.Hour),
					TestVariantStatusUpdateDuration: durationpb.New(6 * time.Hour),
				},
				BqExports: []*configpb.BigQueryExport{
					{
						Table: &configpb.BigQueryExport_BigQueryTable{
							CloudProject: "test-hrd",
							Dataset:      key,
							Table:        "flaky_test_variants",
						},
						Predicate: &pb.AnalyzedTestVariantPredicate{},
					},
				},
			},
		},
	}
}

// Creates a project config with the specified key.
func CreateDummyConfigWithKey(key string) *configpb.ProjectConfig {
	return &configpb.ProjectConfig{
		Project:            createDummyProjectWithKey(key),
		Monorail:           createDummyMonorailProjectWithKey(key),
		BugFilingThreshold: createDummyImpactThreshold(),
		Realms:             createDummyRealmsWithKey(key),
		Clustering:         createDummyClustering(),
	}
}

// Creates a dummy project config with key "chromium".
func CreateDummyConfig() *configpb.ProjectConfig {
	defaulyKey := "chromium"
	return &configpb.ProjectConfig{
		Project:            createDummyProjectWithKey(defaulyKey),
		Monorail:           createDummyMonorailProjectWithKey(defaulyKey),
		BugFilingThreshold: createDummyImpactThreshold(),
		Realms:             createDummyRealmsWithKey(defaulyKey),
		Clustering:         createDummyClustering(),
	}
}
