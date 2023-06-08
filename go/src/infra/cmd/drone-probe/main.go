// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

// Command drone-agent is the client that talks to the drone queen
// service to provide Swarming bots for running tasks against test
// devices.  See the README.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	dockerRunDuration = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "drone_probe_hello_world",
		Help: "drone hello_world metrics",
	})
	dockerImage = "hello-world"
)

// Flag options.
var (
	endpoint      = flag.String("endpoint", "", "prometheus metrics endpoint")
	probeInterval = flag.Duration("probe-interval", 1*time.Minute, "The time period between each probe.")
)

func main() {
	flag.Parse()
	if err := innerMain(); err != nil {
		log.Fatalf("Exiting due to an error: %s", err)
	}
}

func innerMain() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if *endpoint == "" {
		return fmt.Errorf("No prometheus endpoint!")
	}

	// Pull image before probing. We want to exclude download time from probing.
	if err := pullImage(ctx, dockerImage); err != nil {
		return err
	}

	idleConnsClosed := make(chan struct{})
	svr := http.Server{
		Addr: *endpoint,
	}

	ctx = cancelOnSignals(ctx, idleConnsClosed, &svr, 5*time.Minute)
	startProbes(ctx, *probeInterval)
	log.Println("start and serve drone probes")
	http.Handle("/metrics", promhttp.Handler())
	if err := svr.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server ListenAndServe failed: %v", err)
	}
	<-idleConnsClosed
	log.Println("exit")
	return nil
}

// startProbes inserts a probe in time every interval.
func startProbes(ctx context.Context, interval time.Duration) {
	go func() {
		t := time.NewTimer(interval)
		for {
			select {
			case <-t.C:
				runProbe(ctx)
				t.Reset(*probeInterval)
			case <-ctx.Done():
				if !t.Stop() {
					<-t.C
				}
				return
			}
		}
	}()
}

// runProbe captures the time of docker run duration.
func runProbe(ctx context.Context) error {
	timer := prometheus.NewTimer(prometheus.ObserverFunc(dockerRunDuration.Set))
	defer timer.ObserveDuration()
	log.Println("running probe.")
	cmd := exec.Command("docker", "run", "--rm", dockerImage)
	stdout, stderr, err := runExec(ctx, cmd)
	if err != nil {
		log.Printf("run probe docker run faile: stdout=%s, stderr=%s, err=%s", stdout, stderr, err)
		return fmt.Errorf("run probe docker run faile: stdout=%s, stderr=%s, err=%w", stdout, stderr, err)
	}
	log.Println("run probe docker run completed succesfully.")
	return nil
}

// pullImage runs docker pull to download container image.
func pullImage(ctx context.Context, image string) error {
	cmd := exec.Command("docker", "pull", image)
	stdout, stderr, err := runExec(ctx, cmd)
	if err != nil {
		log.Printf("pull image %q failed: stdout=%s, stderr=%s, err=%s", image, stdout, stderr, err)
		return err
	}
	log.Printf("pull image %q: successful pulled.", image)
	return nil
}

// runExec execute cmd and return stdout, stderr, err.
func runExec(ctx context.Context, cmd *exec.Cmd) (stdout, stderr string, err error) {
	var se, so bytes.Buffer
	cmd.Stderr = &se
	cmd.Stdout = &so
	defer func() {
		stdout = so.String()
		stderr = se.String()
	}()
	err = cmd.Run()
	return
}
