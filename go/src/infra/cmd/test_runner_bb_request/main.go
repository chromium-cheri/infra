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
		Test: &skylab_test_runner.Request_Test{
			Harness: &skylab_test_runner.Request_Test_Autotest_{
				Autotest: &skylab_test_runner.Request_Test_Autotest{
					Name:         "dummy_Pass",
					IsClientTest: true,
				},
			},
		},
		SchedulableLabels: inventory.SchedulableLabels{
			Model: &model,
			CriticalPools: []inventory.SchedulableLabels_DUTPool{
				inventory.SchedulableLabels_DUT_POOL_SUITES,
			},
		},
		/* TODO(crbug.com/926538): remove, once expiration is supported.
		ProvisionableDimensions: []string{
			"provisionable-cros-version:octopus-release/R80-12739.3.0",
		},
		ProvisionableDimensionExpiration: time.Second * 30,
		*/
	}
	request, err := a.NewBBRequest()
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
