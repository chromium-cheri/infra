// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !windows

package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"
)

type record struct {
	timestamp     time.Time
	hostname      string
	clientIP      string
	httpMethod    string
	path          string
	status        int
	bodyBytesSent int
	expectedSize  int
	requestTime   float64
	cacheStatus   string
}

// See https://source.corp.google.com/chromium_infra/go/src/infra/cros/cmd/caching-backend/conf-creator/conf_templates.go;l=55
// for the detailed log format definition.
// An example log line:
// 127.0.0.1 - - [2021-06-09T20:24:39+00:00] "GET /download/abc HTTP/1.1" 200 369 "-" 0.000 "-" "curl/7.66.0" "-" -
const logLinePattern = `^(?P<client_ip>\S+) - \S+ \[(?P<timestamp>[^\]]+)\] ` +
	`"(?P<http_method>\S+) (?P<path>\S+)[^"]*" (?P<status>\d+) (?P<body_bytes_sent>\d+) "(?P<upstream_http_content_length>\S+)" ` +
	`(?P<request_time>\d+[\.\d]+) "[^"]+" "[^"]+" "[^"]+" (?P<cache_status>\S+)`

const unknownContentLength = -1

var (
	svcAcctJSONPath = flag.String("service-account-json", "", "Path to JSON file with service account credentials to use")
	cloudProjectID  = flag.String("cloud-project-id", "cros-lab-servers", "ID of the cloud projecdt to upload metrics data to")
	dataset         = flag.String("dataset", "k8s_workloads", "Dataset name of the bigquery tables")
	tableName       = flag.String("table", "pod_info", "Bigquery table name")
	inputLogFile    = flag.String("input-log-file", "/var/log/nginx/gs-cache.access.log", "Nginx access log for gs_cache")
	logRegex        = regexp.MustCompile(logLinePattern)
)

func main() {
	if err := innerMain(); err != nil {
		log.Fatalf("Exiting due to an error: %s", err)
	}
	log.Printf("Exiting successfully")
}

func innerMain() error {
	flag.Parse()

	hostname, err := os.Hostname()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	bq, err := bigquery.NewClient(ctx, *cloudProjectID, option.WithCredentialsFile(*svcAcctJSONPath))
	if err != nil {
		return err
	}
	log.Println("BigQuery client created.")
	r := bq.Dataset(*dataset).Table(*tableName).Inserter()

	readProc, stdout, err := followFile(*inputLogFile)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		readProc.Wait()
	}()

	logLineChan := make(chan string)
	wg.Add(1)
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			logLineChan <- scanner.Text()
		}
		close(logLineChan)
	}()
	err = parseLog(r, hostname, logLineChan)
	if err := stdout.Close(); err != nil {
		log.Printf("Close log file pipe: %s", err)
	}
	wg.Wait()
	return err
}

func followFile(filename string) (*exec.Cmd, io.ReadCloser, error) {
	// Potentially the log file we are paring can be rotated that no new logs
	// will come. Thus we use `tail -F` to follow the file by name instead of
	// file descriptor. However, `tail -F` won't check if the existence of the
	// followed file.
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("start 'tail' command: %s", err)
	}
	cmd := exec.Command("tail", "-n", "0", "-F", *inputLogFile)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, fmt.Errorf("start 'tail' command: %s", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("start 'tail' command: %s", err)
	}
	log.Printf("Start tailing %q", *inputLogFile)
	return cmd, stdout, nil
}

func parseLog(r *bigquery.Inserter, hostname string, c <-chan string) error {
	// Catch signals and try to upload remaining metrics to BigQuery.
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Upload to bigquery in batch to reduce overhead.
	t := time.NewTicker(10 * time.Minute)

	items := make([]*record, 0, 1000)
	for {
		select {
		case <-t.C:
			reportToBigQuery(r, items)
			items = items[:0]
		case sig := <-sigChan:
			log.Printf("caught signal %s, upload the remaining %d result(s) and exit...", sig, len(items))
			reportToBigQuery(r, items)
			return fmt.Errorf("parse log: caught signal %s", sig)
		case line := <-c:
			if r := parseLine(line); r != nil {
				r.hostname = hostname
				items = append(items, r)
			}
		}
	}
}

func parseLine(line string) *record {
	matches := logRegex.FindStringSubmatch(line)
	if len(matches) == 0 {
		return nil
	}

	type groupName string
	groups := make(map[groupName]string)
	for i, group := range logRegex.SubexpNames() {
		// Handle the case of "entire matching group" (i.e. index == 0) and
		// unamed group.
		if i == 0 || group == "" {
			continue
		}
		groups[groupName(group)] = matches[i]
	}
	status, err := strconv.Atoi(groups["status"])
	if err != nil {
		log.Printf("emit metrics: parse status: %s", err)
		return nil
	}
	// Only upload valid requests.
	if status >= http.StatusBadRequest && status < http.StatusInternalServerError {
		log.Printf("Ignore client error %d", status)
		return nil
	}
	path := groups["path"]
	if strings.HasPrefix(path, "/check_health") || strings.HasPrefix(path, "/stage") || strings.HasPrefix(path, "/is_staged") || path == "/static/quick-provision" || path == "/download/chromeos-image-archive" || path == "/download/chromeos-releases" {
		log.Printf("ignore %q", path)
		return nil
	}
	timestamp, err := time.Parse("2006-01-02T15:04:05-07:00", groups["timestamp"])
	if err != nil {
		log.Printf("emit metrics: parse timestamp: %s", err)
		return nil
	}
	requestTime, err := strconv.ParseFloat(groups["request_time"], 64)
	if err != nil {
		log.Printf("emit metrics: parse request time: %s", err)
		return nil
	}
	bodyBytesSent, err := strconv.Atoi(groups["body_bytes_sent"])
	if err != nil {
		log.Printf("emit metrics: parse body_bytes_sent: %s", err)
		return nil
	}

	var expectedSize int
	if groups["upstream_http_content_length"] == "-" {
		expectedSize = unknownContentLength
	} else {
		expectedSize, err = strconv.Atoi(groups["upstream_http_content_length"])
		if err != nil {
			log.Printf("emit metrics: parse upstream_http_content_length: %s", err)
			return nil
		}
	}

	r := &record{
		timestamp:     timestamp,
		clientIP:      groups["client_ip"],
		httpMethod:    groups["http_method"],
		status:        status,
		path:          path,
		bodyBytesSent: bodyBytesSent,
		expectedSize:  expectedSize,
		requestTime:   requestTime,
		cacheStatus:   groups["cache_status"],
	}
	log.Printf("parse result: %v", r)
	return r
}

func (i *record) Save() (row map[string]bigquery.Value, insertID string, err error) {
	row = map[string]bigquery.Value{
		"timestamp":       i.timestamp,
		"hostname":        i.hostname,
		"client_ip":       i.clientIP,
		"http_method":     i.httpMethod,
		"status":          i.status,
		"path":            i.path,
		"body_bytes_sent": i.bodyBytesSent,
		"expected_size":   i.expectedSize,
		"request_time":    i.requestTime,
		"cache":           i.cacheStatus,
	}
	return row, "", nil
}

func reportToBigQuery(r *bigquery.Inserter, items []*record) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := r.Put(ctx, items); err != nil {
		log.Printf("Put record to bigquery failed: %s", err)
	} else {
		log.Printf("Put %d record(s) to bigquery", len(items))
	}
}
