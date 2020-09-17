// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"

	"net/url"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc/codes"
)

// cache implements the logic for the CacheForDut method and runs as a goroutine.
func (s *server) cache(ctx context.Context, gsURL string, dutName string, opName string) {
	log.Printf("CacheForDut: Started Operation = %v", opName)
	var opResult *longrunning.Operation_Response
	opError := &longrunning.Operation_Error{
		Error: &longrunning.Status{
			Code:    int32(codes.Unknown),
			Message: fmt.Sprintf("Operation failed due to unknown error."),
		},
	}

	defer func() {
		if opResult != nil {
			if err := s.lroMgr.setResult(opName, opResult); err != nil {
				log.Printf("CacheForDut: failed while updating result due to: %s", err)
			}
		} else {
			if err := s.lroMgr.setError(opName, opError); err != nil {
				log.Printf("CacheForDut: failed while updating error due to: %s", err)
			}
		}
		log.Printf("CacheForDut: Operation Completed = %v", opName)
	}()

	parsedURL, err := url.Parse(gsURL)
	if err != nil {
		fmt.Println(err)
	}
	path := parsedURL.Host + parsedURL.Path

	// Devserver URL to be used. In the "real" CacheForDut implementation,
	// devservers should be resolved here.
	baseURL := "http://chromeos6-devserver2.cros:8888/download/"

	a, _ := ptypes.MarshalAny(
		&tls.CacheForDutResponse{
			Url: baseURL + path,
		},
	)
	opResult = &longrunning.Operation_Response{
		Response: a,
	}
}
