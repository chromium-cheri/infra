// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"net/http"
)

type builderHealthServer struct {
}

func (s *builderHealthServer) Generate(rw http.ResponseWriter, r *http.Request) {
	rw.Write([]byte("hello world\n"))
}

func main() {
	srv := builderHealthServer{}
	http.HandleFunc("/internal/cron/builder-health-indicators/generate", srv.Generate)
	http.ListenAndServe(":8080", nil)
}
