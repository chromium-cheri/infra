// Copyright 2022 Google LLC. All Rights Reserved.

// Binary metrics_get retrieves metrics data from stackdriver.
//
// Usage:
//  $ metrics_get --project $PROJECT_ID --filter '...' --end_time YYYY-MM-DDThh:mm:dd.ss
//
//  $ metrics_get --project_id goma-rbe-chromium --filter \
//   'metric.type="kubernetes.io/container/memory/request_utilization"
//    resource.labels.container_name="esp"' | \
//   jq --slurp -r 'sort_by(.points[0].value.Value.DoubleValue) |
//         reverse | .[] | \
//         select(.points[0].value.Value.DoubleValue >= 0.5) | \
//         [.resource.labels.pod_name, .points[0].value.Value.DoubleValue] | \
//         @tsv'
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	monitoring "cloud.google.com/go/monitoring/apiv3"
	"google.golang.org/api/iterator"
	monitoringpb "google.golang.org/genproto/googleapis/monitoring/v3"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	projectID  = flag.String("project_id", "cxx-compiler-service", "Project ID")
	filter     = flag.String("filter", "", "metrics filter")
	endTimeStr = flag.String("end_time", "now", "end time in RFC3339")
	duration   = flag.Duration("duration", 10*time.Minute, "duration")
)

func main() {
	flag.Parse()

	ctx := context.Background()

	c, err := monitoring.NewMetricClient(ctx)
	if err != nil {
		log.Fatalf("failed to create metric client: %v", err)
	}
	defer c.Close()

	endTime := time.Now()
	if *endTimeStr != "" && *endTimeStr != "now" {
		endTime, err = time.Parse(time.RFC3339, *endTimeStr)
		if err != nil {
			log.Fatalf("bad endtime %q: %v", *endTimeStr, err)
		}
	}
	startTime := endTime.Add(-*duration)

	req := &monitoringpb.ListTimeSeriesRequest{
		Name:   "projects/" + *projectID,
		Filter: *filter,
		Interval: &monitoringpb.TimeInterval{
			StartTime: timestamppb.New(startTime),
			EndTime:   timestamppb.New(endTime),
		},
	}
	iter := c.ListTimeSeries(ctx, req)

	for {
		resp, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatalf("could not read time series value, %v ", err)
		}
		b, err := json.Marshal(resp)
		if err != nil {
			log.Fatalf("failed to marshal json %s: %v", resp, err)
		}
		fmt.Printf("%s\n", b)
	}
}
