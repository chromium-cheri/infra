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
	address = "localhost:43161"
)

func toCTPTestCase(metadata *api.TestCaseMetadata) *api.CTPTestCase {
	// Build HwRequirements
	hw_requirement := api.HWRequirements{}
	for _, dep := range metadata.TestCase.Dependencies {
		// Build a ProvisionInfo for each dependency from metadata, and store it in
		// a HwDefinition object.
		provision_info := api.ProvisionInfo{
			Identifier: dep.Value,
		}
		hw_definition := api.SwarmingDefinition{
			ProvisionInfo: []*api.ProvisionInfo{&provision_info},
		}

		hw_requirement.HwDefinition = append(
			hw_requirement.HwDefinition, &hw_definition)
	}

	return &api.CTPTestCase{
		Name:           metadata.TestCase.Name,
		HwRequirements: []*api.HWRequirements{&hw_requirement},
		Metadata:       metadata,
	}

}

func main() {
	in, err := ioutil.ReadFile("request.json")
	if err != nil {
		fmt.Println("Failed to read request.json file")
		os.Exit(1)
	}

	req := &api.CrosTestFinderRequest{}
	err = protojson.Unmarshal(in, req)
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

	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		fmt.Printf("err while dialing: %s", err)
	}
	defer conn.Close()

	ctx := context.Background()
	client := api.NewTestFinderServiceClient(conn)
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

	test_plan := &api.InternalTestplan{}
	for _, metadata := range metadata_list.TestCasesMetadata.Values {
		test_plan.TestCases = append(test_plan.TestCases, toCTPTestCase(metadata))
	}

	fmt.Printf("%s", protojson.Format(test_plan))
}
