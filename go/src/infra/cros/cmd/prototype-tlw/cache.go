// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc/codes"
)

func (s *server) cache(req *tls.CacheForDutRequest, op *longrunning.Operation) {
	log.Printf("CacheForDut: Started Operation = %v", op)

	defer func() {
		op.Done = true
		if err := s.lroMgr.update(op); err != nil {
			log.Printf("CacheForDut: failed due to: %s", err)
		}
		log.Printf("CacheForDut: Operation Completed = %v", op)
	}()

	gsURL := req.GetUrl()
	if gsURL == "" {
		op.Result = &longrunning.Operation_Error{
			Error: &longrunning.Status{
				Code:    int32(codes.InvalidArgument),
				Message: fmt.Sprintf("CacheForDut: unsupported gsURL in request"),
			},
		}
		return
	}

	dutName := req.GetDutName()
	if dutName == "" {
		op.Result = &longrunning.Operation_Error{
			Error: &longrunning.Status{
				Code:    int32(codes.InvalidArgument),
				Message: fmt.Sprintf("CacheForDut: unsupported dutName in request"),
			},
		}
		return
	}

	// Placeholder for the devserver URL to be used. In the "real" CacheForDut implementation,
	// devservers should be resolved here.
	baseURL := "http://127.0.0.1:8082/static/"
	derivedURLArgs := strings.Trim(strings.Split(gsURL, ":")[1], "//")

	a, _ := ptypes.MarshalAny(
		&tls.CacheForDutResponse{
			Url: baseURL + derivedURLArgs,
		},
	)
	op.Result = &longrunning.Operation_Response{
		Response: a,
	}

}
