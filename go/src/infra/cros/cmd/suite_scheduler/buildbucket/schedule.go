// Package buildbucket implements the interface required to schedule builder
// requests on the LUCI BuildBucket architecture.
package buildbucket

import (
	"context"
	"fmt"
	"infra/cmdsupport/cmdlib"

	"go.chromium.org/luci/auth/client/authcli"
	bb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/grpc/prpc"

	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/structpb"
)

// buildBucketHost is the URL host for the BuildBucket API.
const buildBucketHost = "cr-buildbucket.appspot.com"

var (
	ctpBuilderIDProd = bb.BuilderID{
		Project: "chromeos",
		Bucket:  "testplatform",
		Builder: "cros_test_platform",
	}
	ctpBuilderIDStaging = bb.BuilderID{
		Project: "chromeos",
		Bucket:  "testplatform",
		Builder: "cros_test_platform-staging",
	}
)

// Scheduler interface type describes the BB API functionality connection.
type Scheduler interface {
	Schedule(ctpRequest *requestpb.Request) (*bb.Build, error)
}

// client implements the Scheduler interface.
type client struct {
	ctx               context.Context
	buildBucketClient bb.BuildsClient
	isProd            bool
	dryRun            bool
}

// InitScheduler returns an operable Scheduler interface.
func InitScheduler(ctx context.Context, authOpts *authcli.Flags, isProd, dryRun bool) (Scheduler, error) {
	// Build the underlying HTTP client with the proper Auth Scoping.
	httpClient, err := cmdlib.NewHTTPClient(ctx, authOpts)
	if err != nil {
		return nil, err
	}

	// Form the custom prpc client that LUCI requires.
	prpcClient := &prpc.Client{
		C:    httpClient,
		Host: buildBucketHost,
	}

	return &client{
		ctx:               ctx,
		buildBucketClient: bb.NewBuildsClient(prpcClient),
		isProd:            isProd,
		dryRun:            dryRun,
	}, nil
}

// ctpToBBRequest transforms the CTP request into a BuildBucket serviceable
// scheduling request.
func ctpToBBRequest(ctpRequest *requestpb.Request) (*bb.ScheduleBuildRequest, error) {
	// The BuildBucket request requires a special type of proto struct type.
	// Before we can form that type we need to json-ize our CTP request.
	msgJson, err := protojson.Marshal(ctpRequest)
	if err != nil {
		return nil, err

	}

	// Now that we have the raw json unmarshal the text into the "generic" proto
	// struct.
	// NOTE: The default unmarshall-er from the protojson package does not throw
	// errors on unknown JSON fields. This is required because the generic
	// struct and CTP struct do not share any field names. If a different
	// unmarshall-er is chosen down the line, ensure that this functionality is
	// maintained.
	properties := &structpb.Struct{}
	err = protojson.Unmarshal(msgJson, properties)
	if err != nil {
		return nil, err
	}

	// TODO(juahurta): Adjust this request generation on if the request is to prod/staging or
	// dryrun/live.
	schedulerRequest := &bb.ScheduleBuildRequest{
		Builder:    &ctpBuilderIDStaging,
		Properties: properties,
		Tags:       []*bb.StringPair{},
		Priority:   0,
	}

	// TODO: remove testing logging
	fmt.Printf("Request:\n\t%+v\n", schedulerRequest)
	return schedulerRequest, nil
}

// ctpToBBRequest transforms the CTP request into a BuildBucket serviceable
// scheduling request.
// TODO(juahurta): Once the infra/proto rolls the properties type up to
// pkg.go.dev turn this into the request builder.
func ctpToBBRequest2(ctpRequest *requestpb.Request) (*bb.ScheduleBuildRequest, error) {
	// The BuildBucket request requires a special type of proto struct type.
	// Before we can form that type we need to json-ize our CTP request.
	msgJson, err := protojson.Marshal(ctpRequest)
	if err != nil {
		return nil, err

	}
	key := ctpRequest.TestPlan.Suite[0].Name

	// TODO(juahurta):  Once the infra/proto rolls the properties type up to
	// pkg.go.dev import and use that package.
	recipeProto := &CrosTestPlatformProperties{
		Requests: map[string]*requestpb.Request{
			key: ctpRequest,
		},
	}

	msgJson, err = protojson.Marshal(recipeProto)

	// Now that we have the raw json unmarshal the text into the "generic" proto
	// struct.
	// NOTE: The default unmarshall-er from the protojson package does not throw
	// errors on unknown JSON fields. This is required because the generic
	// struct and CTP struct do not share any field names. If a different
	// unmarshall-er is chosen down the line, ensure that this functionality is
	// maintained.
	properties := &structpb.Struct{}
	err = protojson.Unmarshal(msgJson, properties)
	if err != nil {
		return nil, err
	}

	// TODO(juahurta): Adjust this request generation on if the request is to prod/staging or
	// dryrun/live.
	schedulerRequest := &bb.ScheduleBuildRequest{
		Builder:    &ctpBuilderIDStaging,
		Properties: properties,
		Tags:       []*bb.StringPair{},
		Priority:   0,
	}

	// TODO: remove testing logging
	fmt.Printf("Request:\n\t%+v\n\n", schedulerRequest)
	fmt.Println(string(msgJson))
	return schedulerRequest, nil
}

// Schedule takes in a CTP request and schedules it via the BuildBucket API.
func (c *client) Schedule(ctpRequest *requestpb.Request) (*bb.Build, error) {
	schedulerRequest, err := ctpToBBRequest2(ctpRequest)
	if err != nil {
		return nil, err
	}

	// return nil, nil

	// TODO(juahurta): Handle the response from the schedule build function.
	build, err := c.buildBucketClient.ScheduleBuild(c.ctx, schedulerRequest)
	if err != nil {
		return nil, err
	}
	// TODO: remove testing logging
	fmt.Printf("http://go/bbid/%d\n%+v\n", build.Id, build)

	return build, nil
}

// ctpListToBatchRequest transforms the provided CTP requests into BuildBucket
// batch request with a max size of 200.
func ctpListToBatchRequest(ctpRequests []*requestpb.Request) ([]*bb.BatchRequest, error) {
	batchRequests := []*bb.BatchRequest{}

	currentRequest := &bb.BatchRequest{}
	for _, ctpRequest := range ctpRequests {
		// NOTE: The BuildBucket API allows for a maximum of 200 requests per
		// batch so to adhere to this rule we need to implement the following
		// check.
		if len(currentRequest.Requests) == 200 {
			batchRequests = append(batchRequests, currentRequest)
			currentRequest = &bb.BatchRequest{}
		}

		schedulerRequest, err := ctpToBBRequest(ctpRequest)
		if err != nil {
			return nil, err
		}

		// NOTE: The batch client is indifferent to the type of request so to
		// allow for the semi-generic type we must nest the proto as seen.
		batchRequest := &bb.BatchRequest_Request{
			Request: &bb.BatchRequest_Request_ScheduleBuild{
				ScheduleBuild: schedulerRequest,
			},
		}

		currentRequest.Requests = append(currentRequest.Requests, batchRequest)
	}
	// The final currentRequest will never be added to the BatchRequest list
	// during the loop. Add it in manually here.
	batchRequests = append(batchRequests, currentRequest)

	return batchRequests, nil
}

// BatchSchedule takes in a list of requests and schedules them via the
// BuildBucket batch API.
func (c *client) BatchSchedule(ctpRequests []*requestpb.Request) ([]*bb.BatchResponse, error) {
	// Noop, exit early to avoid scheduling an empty batch.
	if len(ctpRequests) == 0 {
		// Probably do some sort of logging here saying that there was no
		// requests passed in so the operation was a noop.
		return nil, nil
	}

	batchRequests, err := ctpListToBatchRequest(ctpRequests)
	if err != nil {
		return nil, err
	}

	responses := []*bb.BatchResponse{}
	for _, batch := range batchRequests {
		// TODO(juahurta): Handle the response from the schedule build function.
		tempResponse, err := c.buildBucketClient.Batch(c.ctx, batch)
		if err != nil {
			return nil, err
		}

		responses = append(responses, tempResponse)

	}

	return responses, nil
}
