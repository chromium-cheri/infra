// package request will build and return a CTP request to be handled by the CTP
// BuildBucket builder.
package main

import (
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	infrapb "go.chromium.org/chromiumos/infra/proto/go/testplans"
)

const (
	GS_PREFIX              = "gs://chromeos-image-archive/"
	CONTAINER_METADATA_LOC = "metadata/containers.jsonpb"
	MAX_RETRY              = 3
)

// Decouple this ridiculous logic. If the pool is in the managed
// enum list then give a managed pool. If not then use an
// unmanaged one that's just a string.
func stringToPoolThing(pool string) *requestpb.Request_Params_Scheduling_ManagedPool_ {
	return nil
}

// getSwarmingDimensions reads the configs runOptions dimensions and formats
// them how the CTP request expects them.
func getSwarmingDimensions(config *infrapb.SchedulerConfig) []string {
	dims := []string{}

	for _, dim := range config.RunOptions.Dimensions {
		str := fmt.Sprintf("%s:%s", dim.Key, dim.Value)

		dims = append(dims, str)
	}
	return dims
}

// Build target in this case means <build-target>/image-version. E.g. corsola-release/R118-15604.36.0
func getBuildTarget() string {
	return ""
}

// buildCTPRequests takes information from a SuSch config and builds the
// corresponding CTP request.
func buildCTPRequest(config *infrapb.SchedulerConfig) (*requestpb.Request, error) {
	request := &requestpb.Request{
		Params: &requestpb.Request_Params{
			HardwareAttributes: &requestpb.Request_Params_HardwareAttributes{
				// This potentially may not be needed
				Model: "",
			},
			SoftwareAttributes: &requestpb.Request_Params_SoftwareAttributes{
				BuildTarget: &chromiumos.BuildTarget{
					Name: getBuildTarget(),
				},
			},

			FreeformAttributes: &requestpb.Request_Params_FreeformAttributes{
				// Madness
				SwarmingDimensions: getSwarmingDimensions(config),
			},
			SoftwareDependencies: []*requestpb.Request_Params_SoftwareDependency{
				{
					// TODO(juahurta): Get build information from the
					// release-build pipeline.
					Dep: &requestpb.Request_Params_SoftwareDependency_ChromeosBuild{
						ChromeosBuild: "",
					},
				},
			},
			Scheduling: &requestpb.Request_Params_Scheduling{

				// Decouple this ridiculous logic. If the pool is in the managed
				// enum list then give a managed pool. If not then use an
				// unmanaged one that's just a string.
				Pool: stringToPoolThing(config.PoolOptions.Pool),

				// Use some default 55 value maybe. Ignored if using a QS account
				Priority: 0,
				// only use if there is an account.
				QsAccount: config.PoolOptions.QsAccount,
			},

			// If true then MAX_RETRY
			Retry: &requestpb.Request_Params_Retry{
				Allow: true,
				Max:   MAX_RETRY,
			},

			Metadata: &requestpb.Request_Params_Metadata{
				// Some gsURL
				TestMetadataUrl: GS_PREFIX + "some path info",
				// Some gsURL same as above
				DebugSymbolsArchiveUrl: GS_PREFIX + "some path info",

				ContainerMetadataUrl: GS_PREFIX + "some path info" + CONTAINER_METADATA_LOC,
			},

			// We need to determine what is default here so we don't auto close
			// any requests.
			Time: &requestpb.Request_Params_Time{},
			// This probably will need some value where we pull tags
			Decorations: &requestpb.Request_Params_Decorations{},
			RunViaCft:   config.RunOptions.RunViaCft,
			Results:     &requestpb.Request_Params_ResultsUploadConfig{},
		},
		TestPlan: &requestpb.Request_TestPlan{
			Suite: []*requestpb.Request_Suite{
				{
					Name: config.Name,
				},
			},
			TagCriteria: config.RunOptions.TagCriteria,
			Seed:        0,
			TestArgs:    &api.AutotestExecutionMetadata{},
			TotalShards: 0,
			MaxInShard:  0,
		},
	}

	fmt.Printf("request %s\n", request.String())
	return request, nil
}

func main() {
	buildCTPRequest(nil)
}
