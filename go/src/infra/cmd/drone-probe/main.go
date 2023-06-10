// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command drone-probe is the metrics service to measure docker run latency.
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

const (
	dockerImage = "hello-world"
)

var (
	dockerRunDuration = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "drone_docker_invocation_latency",
		Help: "measures docker run latency",
	})
)

// Flag options.
var (
	address       = flag.String("address", "", "prometheus metrics address")
	probeInterval = flag.Duration("probe-interval", 1*time.Minute, "The time period between each probe.")
)

func main() {
	flag.Parse()
	// move the "prefix" from the beginning of the line to before the message
	log.SetFlags(log.Flags() | 64)
	if err := innerMain(); err != nil {
		log.Fatalf("Exiting due to an error: %s", err)
	}
}

func innerMain() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx, cancel = notifySIGTERM(ctx)
	defer cancel()
	if *address == "" {
		return fmt.Errorf("No prometheus address")
	}

	// Pull image before probing. We want to exclude download time from probing.
	if err := pullImage(ctx, dockerImage); err != nil {
		return err
	}

	idleConnsClosed := make(chan struct{})
	svr := http.Server{
		Addr: *address,
	}

	go notifyShutdown(ctx, idleConnsClosed, &svr, 5*time.Minute)
	go startProbes(ctx, *probeInterval)
	log.Println("Start and serve drone probes")
	http.Handle("/metrics", promhttp.Handler())
	if err := svr.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("HTTP server ListenAndServe failed: %v", err)
	}
	<-idleConnsClosed
	log.Println("Exit drone-probe service")
	return nil
}

// startProbes inserts a probe in time every interval.
func startProbes(ctx context.Context, interval time.Duration) {
	t := time.NewTimer(interval)
	for {
		select {
		case <-t.C:
			runProbe(ctx)
			t.Reset(interval)
		case <-ctx.Done():
			if !t.Stop() {
				<-t.C
			}
			return
		}
	}
}

// runProbe captures the time of docker run duration.
func runProbe(ctx context.Context) error {
	timer := prometheus.NewTimer(prometheus.ObserverFunc(dockerRunDuration.Set))
	defer timer.ObserveDuration()
	log.Println("Running probe")
	cmd := exec.Command("docker", "run", "--rm", dockerImage)
	_, _, err := runExec(ctx, cmd)
	if err != nil {
		return fmt.Errorf("Run probe docker run failed: err=%w", err)
	}
	log.Println("Run probe docker run completed succesfully")
	return nil
}

// pullImage runs docker pull to download container image.
func pullImage(ctx context.Context, image string) error {
	cmd := exec.Command("docker", "pull", image)
	_, _, err := runExec(ctx, cmd)
	if err != nil {
		return err
	}
	log.Printf("Pull image %q: successful pulled", image)
	return nil
}

// runExec execute cmd and return stdout, stderr, err.
func runExec(ctx context.Context, cmd *exec.Cmd) (stdout, stderr string, err error) {
	var se, so bytes.Buffer
	cmd.Stderr = &se
	cmd.Stdout = &so
	err = cmd.Run()
	stdout = so.String()
	stderr = se.String()
	if err != nil {
		log.SetPrefix(fmt.Sprintf("Command %q failed: stdout: ", cmd.String()))
		log.Printf("%q", stdout)
		log.SetPrefix(fmt.Sprintf("Command %q failed: stderr: ", cmd.String()))
		log.SetPrefix("stderr: ")
		log.Printf("%q", stderr)
		log.SetPrefix(fmt.Sprintf("Command %q failed: err: ", cmd.String()))
		log.Printf("%q", err)
		log.SetPrefix("")
	}
	return stdout, stderr, err
}

func notifyShutdown(ctx context.Context, idleConns chan struct{}, svr *http.Server, gracePeriod time.Duration) {
	select {
	case <-ctx.Done():
		log.Printf("Gracefully shutting down drone-probe")
		ctx, cancel := context.WithTimeout(ctx, gracePeriod)
		defer cancel()
		if err := svr.Shutdown(ctx); err != nil {
			log.Printf("Shutdown drone-probe unsuccesfully: %v", err)
		} else {
			log.Printf("Shutdown drone-probe successfully")
		}
		close(idleConns)
	}
}
