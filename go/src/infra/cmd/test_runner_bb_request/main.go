package main

import (
	"fmt"
	"infra/libs/skylab/inventory"
	"infra/libs/skylab/request"

	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
)

func main() {
	model := "blooglet"
	a := request.Args{
		BuilderID: &buildbucket_pb.BuilderID{
			Bucket:  "test_runner",
			Builder: "test_runner",
			Project: "chromeos",
		},
		TestRunnerRequest: &skylab_test_runner.Request{
			Prejob: &skylab_test_runner.Request_Prejob{
				ProvisionableLabels: map[string]string{
					"cros-version": "octopus-release/R80-12739.3.0",
				},
			},
			Test: &skylab_test_runner.Request_Test{
				Harness: &skylab_test_runner.Request_Test_Autotest_{
					Autotest: &skylab_test_runner.Request_Test_Autotest{
						Name:         "provision_Autoupdate.double",
						IsClientTest: true,
					},
				},
			},
		},
		SchedulableLabels: inventory.SchedulableLabels{
			Model: &model,
			CriticalPools: []inventory.SchedulableLabels_DUTPool{
				inventory.SchedulableLabels_DUT_POOL_SUITES,
			},
		},
		/*
			ProvisionableDimensions: []string{
				"provisionable-cros-version:octopus-release/R80-12739.3.0",
			},
		*/
	}
	request, err := a.BuildbucketNewBuildRequest()
	if err != nil {
		panic(err.Error())
	}
	batch := &buildbucket_pb.BatchRequest{
		Requests: []*buildbucket_pb.BatchRequest_Request{
			{
				Request: &buildbucket_pb.BatchRequest_Request_ScheduleBuild{
					ScheduleBuild: request,
				},
			},
		},
	}
	m := jsonpb.Marshaler{}
	jsonStr, err := m.MarshalToString(batch)
	if err != nil {
		panic(err.Error())
	}
	fmt.Println(jsonStr)
}
