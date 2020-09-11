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
	// log.Println(&op)
	defer func() {
		op.Done = true

		// resp := &tls.CacheForDutResponse{}
		// if err := ptypes.UnmarshalAny(op.GetResponse(), resp); err != nil {
		// 	panic("Unmarshal response error")
		// }
		// fmt.Println("*****")
		// fmt.Println(resp.GetUrl())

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

	// Devserver URL to be used. In the "real" CacheForDut implementation,
	// devservers should be resolved here.
	a, _ := ptypes.MarshalAny(
		&tls.CacheForDutResponse{
			Url: "http://chromeos6-devserver2.cros:8888/download/" + strings.Trim(strings.Split(gsURL, ":")[1], "//"),
		},
	)

	op.Result = &longrunning.Operation_Response{
		Response: a,
	}

}
