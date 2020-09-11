// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc"
)

func main() {
	var (
		addr    string = "localhost:7152"
		dutName string = "chromeos6-row4-rack12-host7.cros"
		//Alternatively you can use the DUT name.
		//dutName string = "chromeos6-row4-rack12-host7.cros"
	)
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	c := tls.NewWiringClient(conn)
	opcli := longrunning.NewOperationsClient(conn)
	ctx := context.Background()

	lro, err := c.CacheForDut(ctx, &tls.CacheForDutRequest{
		DutName: dutName,
		Url:     "gs://chromeos-image-archive/eve-release/R86-13320.0.0/chromeos_R86-13320.0.0_eve_full_dev.bin",
	})
	if err != nil {
		fmt.Println(err)
		panic("RPC error")
	}

	// Query longrunning.Operation every second.
	for {
		if lro.GetDone() {
			break
		}
		time.Sleep(time.Second)
		lro, err := opcli.GetOperation(ctx, &longrunning.GetOperationRequest{
			Name: lro.GetName(),
		})
		fmt.Printf("%v\n", lro)
		if err != nil {
			panic("RPC error")
		}
	}
	if errStatus := lro.GetError(); errStatus != nil {
		panic("Operation error")
	}
	resp := &tls.CacheForDutResponse{}
	if err := ptypes.UnmarshalAny(lro.GetResponse(), resp); err != nil {
		panic("Unmarshal response error")
	}
}
