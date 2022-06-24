package main

import (
	"fmt"

	pb "go.chromium.org/chromiumos/config/go/test/api"
)

func convertCrosDutRequest(req *pb.StartTemplatedContainerRequest) (*pb.StartContainerRequest, error) {
	flags := req.GetCrosDutTemplate().GetFlags()
	dutServerPort := fmt.Sprint(flags.GetPort())
	return &pb.StartContainerRequest{Name: req.Name, ContainerImage: req.ContainerImage,
		AdditionalOptions: []string{"--expose", dutServerPort},
		StartCommand: []string{"cros-dut", "-cache_address", flags.CacheAddress,
			"-dut_address", flags.DutAddress, "-port", dutServerPort}}, nil
}
