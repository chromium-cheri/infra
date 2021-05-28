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

	"infra/cros/cmd/caching-backend/nginx-access-log-metrics/internal/bquploader"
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

// See https://chromium.googlesource.com/infra/infra/+/refs/heads/main/go/src/infra/cros/cmd/caching-backend/conf-creator/conf_templates.go#55
// for the detailed log format definition.
// An example log line:
// 127.0.0.1 - - [2021-06-09T20:24:39+00:00] "GET /download/abc HTTP/1.1" 200 369 "-" 0.000 "-" "curl/7.66.0" "-" -
const logLinePattern = `^(?P<client_ip>\S+) - \S+ \[(?P<timestamp>[^\]]+)\] ` +
	`"(?P<http_method>\S+) (?P<path>\S+)[^"]*" (?P<status>\d+) (?P<body_bytes_sent>\d+) "(?P<upstream_http_content_length>\S+)" ` +
	`(?P<request_time>\d+[\.\d]+) "[^"]+" "[^"]+" "[^"]+" (?P<cache_status>\S+)`

var logRegex = regexp.MustCompile(logLinePattern)

var (
	svcAcctJSONPath = flag.String("service-account-json", "", "Path to JSON file with service account credentials to use")
	projectID       = flag.String("project-id", "cros-lab-servers", "ID of the cloud projecdt to upload metrics data to")
	dataset         = flag.String("dataset", "caching_backend", "Dataset name of the BigQuery tables")
	tableName       = flag.String("table", "access_log", "BigQuery table name")
	inputLogFile    = flag.String("input-log-file", "/var/log/nginx/gs-cache.access.log", "Nginx access log for gs_cache")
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cancelContextOnSignal(cancel, os.Interrupt, syscall.SIGTERM)

	uploader, err := bquploader.NewBqTickUploader(ctx, *projectID, *dataset, *tableName, 10*time.Minute, option.WithCredentialsFile(*svcAcctJSONPath))
	if err != nil {
		return err
	}
	defer uploader.Close()

	var wg sync.WaitGroup
	scanner, err := scanFile(ctx, *inputLogFile, &wg)
	if err != nil {
		return err
	}
	for scanner.Scan() {
		if r := parseLine(scanner.Text()); r != nil {
			r.hostname = hostname
			uploader.QueueRecord(r)
		}
	}
	wg.Wait()
	return scanner.Err()
}

func cancelContextOnSignal(cancel context.CancelFunc, signals ...os.Signal) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-sigChan
		log.Printf("Caught signal: %s", sig)
		cancel()
	}()
}

// scanFile scans the named log file for updates.
func scanFile(ctx context.Context, filename string, wg *sync.WaitGroup) (*bufio.Scanner, error) {
	// Potentially the log file we are paring can be rotated that no new logs
	// will come. Thus we use `tail -F` to follow the file by name instead of
	// file descriptor. However, `tail -F` won't check if the existence of the
	// followed file.
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return nil, fmt.Errorf("start 'tail' command: %s", err)
	}
	cmd := exec.Command("tail", "-n", "0", "-F", filename)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("start 'tail' command: %s", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start 'tail' command: %s", err)
	}
	log.Printf("Start tailing %q", filename)

	// Goroutines to clean up the 'tail' process. Use the pattern of SIGTERM,
	// timeout, SIGKILL to terminate it.
	terminated := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		cmd.Wait()
		close(terminated)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			log.Printf("stop 'tail': %s", err)
			return
		}
		select {
		case <-terminated:
			log.Printf("'tail' was exited")
		case <-time.After(2 * time.Second):
			if err := cmd.Process.Kill(); err != nil {
				log.Printf("Kill 'tail': %s", err)
				return
			}
			log.Printf("'tail' was killed")
		}
	}()
	return bufio.NewScanner(stdout), nil
}

// parseLine parses a log line and generate a record if the line matches the
// predefined pattern.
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
		log.Printf("Parse status: %s", err)
		return nil
	}
	// Only concern about cache related logs, so ignore client side errors (4xx)
	// and non-cache related requests (e.g. /check_health).
	if status >= http.StatusBadRequest && status < http.StatusInternalServerError {
		log.Printf("Ignore client error %d", status)
		return nil
	}
	path := groups["path"]
	if ignoredPath(path) {
		log.Printf("Ignore path %q", path)
		return nil
	}
	timestamp, err := time.Parse("2006-01-02T15:04:05-07:00", groups["timestamp"])
	if err != nil {
		log.Printf("Parse timestamp: %s", err)
		return nil
	}
	requestTime, err := strconv.ParseFloat(groups["request_time"], 64)
	if err != nil {
		log.Printf("Parse request time: %s", err)
		return nil
	}
	bodyBytesSent, err := strconv.Atoi(groups["body_bytes_sent"])
	if err != nil {
		log.Printf("Parse body_bytes_sent: %s", err)
		return nil
	}

	var expectedSize int
	if groups["upstream_http_content_length"] == "-" {
		// We use -1 to indicate that the size is unknown.
		expectedSize = -1
	} else {
		expectedSize, err = strconv.Atoi(groups["upstream_http_content_length"])
		if err != nil {
			log.Printf("Parse upstream_http_content_length: %s", err)
			return nil
		}
	}

	return &record{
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
}

func ignoredPath(path string) bool {
	return strings.HasPrefix(path, "/check_health") || strings.HasPrefix(path, "/stage") || strings.HasPrefix(path, "/is_staged") ||
		path == "/static/quick-provision" || path == "/download/chromeos-image-archive" || path == "/download/chromeos-releases"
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
	// A unique insert ID can prevent duplicated uploading when the BigQuery client retrys.
	insertID = fmt.Sprintf("%v", row)

	return row, insertID, nil
}
