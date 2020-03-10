// Copyright 2020 The Chromium Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"

	"infra/chromeperf/pinpoint"
)

type pinpointServer struct {
	chromeperf_pinpoint.UnimplementedPinpointServer
}

const (
	port = ":60800"
)

func (s *pinpointServer) CreateJob(ctx context.Context, r *chromeperf_pinpoint.CreateJobRequest) (*chromeperf_pinpoint.PinpointJob, error) {
	// TODO(dberris): Implement the validation here.
	return nil, nil
}

func (s *pinpointServer) GetJob(ctx context.Context, r *chromeperf_pinpoint.GetJobRequest) (*chromeperf_pinpoint.PinpointJob, error) {
	// TODO(dberris): Implement this!
	return nil, nil
}

func (s *pinpointServer) ListJobs(ctx context.Context, r *chromeperf_pinpoint.ListJobsRequest) (*chromeperf_pinpoint.ListJobsResponse, error) {
	// TODO(dberris): Implement this!
	return nil, nil
}

func (s *pinpointServer) CancelJob(ctx context.Context, r *chromeperf_pinpoint.CancelJobRequest) (*chromeperf_pinpoint.PinpointJob, error) {
	// TODO(dberris): Implement this!
	return nil, nil
}

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	s := grpc.NewServer()
	chromeperf_pinpoint.RegisterPinpointServer(s, &pinpointServer{})
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
