// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command drone-prober is the metrics service to measure Docker run latency.
package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/http"
	"time"
)

func main() {

	body, err := xml.Marshal("hi")
	// Get RPC timeout duration from context or use default.
	timeout, err := time.ParseDuration("15s")
	serverURL := fmt.Sprintf("https://rpm-service.cr.sfo36.cr.dev")
	httpClient := &http.Client{Timeout: timeout}
	resp, err := httpClient.Post(serverURL, "text/xml", bytes.NewBuffer(body))
	if err != nil {
		fmt.Println(err, "timeout = %v", timeout)
	} else {
		fmt.Println(resp)
	}
}
