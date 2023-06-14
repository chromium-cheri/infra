// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// command liveness-checker checks the specified service endpoints with
// expectations and sent th result to Monarch.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.chromium.org/luci/common/tsmon"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/target"
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("Error: %s", err)
	}
	log.Printf("Done")
}

func innerMain() error {
	var (
		serviceName         = flag.String("service-name", "", "The service name.")
		serviceEndpoints    = flag.String("service-endpoints", "", "Comma separated service endpoints, e.g. http://service1,http://service2:port.")
		tsmonEndpoint       = flag.String("tsmon-endpoint", "", "URL (including file://, https://, // pubsub://project/topic) to post monitoring metrics to.")
		tsmonCredentialPath = flag.String("tsmon-credential", "", "The credential file for tsmon client")
		timeout             = flag.Int("timeout-second", 30, "Total timeout (in seconds) for the checking.")
	)
	flag.Parse()
	if *serviceName == "" {
		return fmt.Errorf("service name must be specified.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), (time.Duration)(*timeout)*time.Second)
	defer cancel()

	if err := metricsInit(ctx, *serviceName, *tsmonEndpoint, *tsmonCredentialPath); err != nil {
		return fmt.Errorf("metrics init: %s", err)
	}
	defer metricsShutdown(ctx)

	return checkEndpoints(ctx, strings.Split(*serviceEndpoints, ","))
}

// metricsInit sets up the tsmon metrics.
func metricsInit(ctx context.Context, serviceName, tsmonEndpoint, tsmonCredentialPath string) error {
	log.Printf("Setting up metrics...")
	fl := tsmon.NewFlags()
	fl.Endpoint = tsmonEndpoint
	fl.Credentials = tsmonCredentialPath
	fl.Flush = tsmon.FlushAuto
	fl.Target.SetDefaultsFromHostname()
	fl.Target.TargetType = target.TaskType
	fl.Target.TaskServiceName = serviceName
	fl.Target.TaskJobName = serviceName

	if err := tsmon.InitializeFromFlags(ctx, &fl); err != nil {
		return fmt.Errorf("metrics init: %s", err)
	}

	return nil
}

// metricsShutdown stops the tsmon metrics.
func metricsShutdown(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	log.Printf("Shutting down metrics...")
	tsmon.Shutdown(ctx)
}

var serviceLiveness = metric.NewBool("chromeos/fleet/service/liveness",
	"True/False representing service alive/dead",
	nil,
	field.String("endpoint"),
)

// checkEndpoints checks the liveness of a series of endpoints.
func checkEndpoints(ctx context.Context, endpoints []string) error {
	log.Printf("Checking endpoints: %v", endpoints)
	var wg sync.WaitGroup
	for _, e := range endpoints {
		wg.Add(1)
		go func(e string) {
			defer wg.Done()
			if err := checkEndpoint(e); err != nil {
				log.Printf("checking %q: %s", e, err)
				serviceLiveness.Set(ctx, false, e)
			} else {
				log.Printf("checking %q: OK", e)
				serviceLiveness.Set(ctx, true, e)
			}
		}(e)
	}
	wg.Wait()
	return nil
}

// checkEndpoint checks the liveness of a particular endpoint.
func checkEndpoint(e string) error {
	resp, err := http.Get(e)
	if err != nil {
		return fmt.Errorf("check endpoint %q: %s", e, err)
	}
	defer resp.Body.Close()

	// Response code should be in range of [200, 299].
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("check endpoint %q: non-2xx status code: %q", e, resp.Status)
	}
	return nil
}
