// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"os"

	"go.chromium.org/chromiumos/config/go/test/api"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
	"io/ioutil"
)

const (
	address = "localhost:35933"
)

func ToCTPTestCase(metadata *api.TestCaseMetadata) *api.CTPTestCase {
	hw_requirement := api.HWRequirements{}
	for _, dep := range metadata.TestCase.Dependencies {
		hw_requirement.SwarmingLabels = append(hw_requirement.SwarmingLabels, dep.Value)
	}

	return &api.CTPTestCase{
		Name:           metadata.TestCase.Name,
		HwRequirements: []*api.HWRequirements{&hw_requirement},
		Metadata:       metadata,
	}
}

func ToTestFinderRequest(test_plan *api.InternalTestplan) *api.CrosTestFinderRequest {
	// Assumed the field are not `nil`
	test_suite, ok := test_plan.SuiteInfo.SuiteRequest.SuiteRequest.(*api.SuiteRequest_TestSuite)
	if !ok {
		fmt.Println("SuiteRequest is not TestSuite")
	}

	return &api.CrosTestFinderRequest{
		TestSuites:       []*api.TestSuite{test_suite.TestSuite},
		MetadataRequired: true,
	}
}

// Make cros-test-finder request from SuiteInfo.SuiteRequest, and fill in the
// TestCases field with test cases information from cros-test-finder response.
func FillTestCases(
	test_plan *api.InternalTestplan,
	client api.TestFinderServiceClient,
	ctx context.Context) {
	req := ToTestFinderRequest(test_plan)

	resp, err := client.FindTests(ctx, req)
	if err != nil {
		fmt.Printf("Failed to call cros-test-finder API: %s", err)
		os.Exit(1)
	}

	metadata_list, ok := resp.TestSuites[0].Spec.(*api.TestSuite_TestCasesMetadata)
	if !ok {
		fmt.Println("No test cases metadata in the response.")
		os.Exit(1)
	}

	for _, metadata := range metadata_list.TestCasesMetadata.Values {
		test_plan.TestCases = append(test_plan.TestCases, ToCTPTestCase(metadata))
	}
}

func main() {
	test_plan := &api.InternalTestplan{}

	in, err := ioutil.ReadFile("test_plan.json")
	if err != nil {
		fmt.Println("Failed to read test_plan.json file")
		os.Exit(1)
	}

	err = protojson.Unmarshal(in, test_plan)
	if err != nil {
		fmt.Printf("err while unmarshalling: %s", err)
		os.Exit(1)
	}

	/* Read from local json file
	in, err = ioutil.ReadFile("response.json")
	if err != nil {
	  fmt.Println("Failed to read response.json file")
	  os.Exit(1)
	}

	resp := &api.CrosTestFinderResponse{}
	err = protojson.Unmarshal(in, resp)
	*/

	ctx := context.Background()

	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		fmt.Printf("err while dialing: %s", err)
	}
	defer conn.Close()
	client := api.NewTestFinderServiceClient(conn)

	FillTestCases(test_plan, client, ctx)

	fmt.Printf("%s", protojson.Format(test_plan))
}
