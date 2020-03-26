package main

import (
	"fmt"
	"time"

	"infra/libs/skylab/inventory"
	"infra/libs/skylab/request"

	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
)

func main() {
	board := "coral"
	a := request.Args{
		TestRunnerRequest: &skylab_test_runner.Request {
			Test: &skylab_test_runner.Request_Test{
				Harness: &skylab_test_runner.Request_Test_Autotest_{
					Autotest: &skylab_test_runner.Request_Test_Autotest{
						Name:         "dummy_Pass",
						IsClientTest: true,
					},
				},
			},
		},
		SchedulableLabels: inventory.SchedulableLabels{
			Board: &board,
			CriticalPools: []inventory.SchedulableLabels_DUTPool{
				inventory.SchedulableLabels_DUT_POOL_QUOTA,
			},
		},
		ProvisionableDimensions: []string{
			"provisionable-cros-version:octopus-release/R80-12739.3.0",
		},
		ProvisionableDimensionExpiration: time.Second * 60,
	}
	request, err := a.NewBBRequest(&buildbucket_pb.BuilderID{
		Bucket:  "test_runner",
		Builder: "test_runner",
		Project: "chromeos",
	})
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
