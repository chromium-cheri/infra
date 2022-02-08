// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc"
)

func provision(addr, dutName string) {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	c := tls.NewCommonClient(conn)
	ctx := context.TODO()

	req := tls.ProvisionDutRequest{
		Name: dutName,
		TargetBuild: &tls.ChromeOsImage{
			PathOneof: &tls.ChromeOsImage_GsPathPrefix{
				GsPathPrefix: "gs://chromeos-image-archive/octopus-cq/R93-13994.0.0-48926-8846125863974644176",
			},
		},
	}
	op, err := c.ProvisionDut(ctx, &req)
	if err != nil {
		panic(err)
	}
	opName := op.Name
	fmt.Printf("%v %v\n\n", op, err)

	c_lro := longrunning.NewOperationsClient(conn)
	ctx = context.TODO()
	op, err = c_lro.WaitOperation(ctx, &longrunning.WaitOperationRequest{
		Name: opName,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v\n\n", op)
}

func provisionLacros(addr, dutName string) {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	ctx := context.Background()

	req := tls.ProvisionLacrosRequest{
		Name: dutName,
		Image: &tls.ProvisionLacrosRequest_LacrosImage{
			PathOneof: &tls.ProvisionLacrosRequest_LacrosImage_GsPathPrefix{
				GsPathPrefix: "gs://lacros-poc/experimental/lacros/lacros-amd64-generic-chrome-fyi/21/url_unittests",
			},
		},
	}
	c := tls.NewCommonClient(conn)
	op, err := c.ProvisionLacros(ctx, &req)
	if err != nil {
		panic(err)
	}
	opName := op.Name
	fmt.Printf("%v %v\n\n", op, err)

	c_lro := longrunning.NewOperationsClient(conn)
	op, err = c_lro.WaitOperation(ctx, &longrunning.WaitOperationRequest{
		Name: opName,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v\n\n", op)
}

func main() {
	var (
		addr    string = "localhost:7152"
		dutName string = "chromeos6-row15-rack13-host5.cros"
		//Alternatively you can use the DUT name.
		//dutName string = "chromeos6-row4-rack12-host7.cros"
	)
	provision(addr, dutName)
	provisionLacros(addr, dutName)

}
