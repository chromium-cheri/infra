// Copyright 2020 The Chromium OS Authors. All rights reserved.  // Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Hello there

package main

import (
        "context"
        "fmt"
        "io"
        //"time"

        //"github.com/golang/protobuf/ptypes"
        "go.chromium.org/chromiumos/config/go/api/test/tls"
        "go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
        //"google.golang.org/genproto/googleapis/rpc/errdetails"
        "google.golang.org/grpc"
)

var (
        addr    string = "localhost:7152"
        dutName string = "uselocalhostport"
	buildTarget string = "gs://chromeos-image-archive/brya-release/R111-15311.0.0"
)

var opName string

func provision() {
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
                                GsPathPrefix: buildTarget,
                        },
                },
                //DlcSpecs: []*tls.ProvisionDutRequest_DLCSpec{
                //      &tls.ProvisionDutRequest_DLCSpec{
                //              Id: "pita",
                //      },
                //      &tls.ProvisionDutRequest_DLCSpec{
                //              Id: "termina-dlc",
                //      },
                //},
        }
        op, err := c.ProvisionDut(ctx, &req)
        if err != nil {
                panic(err)
        }
        opName := op.Name
        fmt.Printf("%v %v\n\n", op, err)
        fmt.Printf("Provisioning DUT")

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

//func provision_lacros() {
//        conn, err := grpc.Dial(addr, grpc.WithInsecure())
//        if err != nil {
//                panic(err)
//        }
//        defer conn.Close()
//        c := tls.NewCommonClient(conn)
//        ctx := context.TODO()
//
//        req := tls.ProvisionLacrosRequest{
//                Name: dutName,
//                Image: &tls.ProvisionLacrosRequest_LacrosImage{
//                        PathOneof: &tls.ProvisionLacrosRequest_LacrosImage_GsPathPrefix{
//				//GsPathPrefix: "gs://chrome-unsigned/desktop-5c0tCh/111.0.5531.0/lacros64",
//                                GsPathPrefix: "gs://chrome-test-builds/lacros/8792334357852411521/lacros_all_tast_tests",
//                        },
//                },
//        }
//        op, err := c.ProvisionLacros(ctx, &req)
//        if err != nil {
//                panic(err)
//        }
//        opName := op.Name
//        fmt.Printf("%v %v\n\n", op, err)
//        fmt.Printf("Provisioning Lacros")
//
//        c_lro := longrunning.NewOperationsClient(conn)
//        ctx = context.TODO()
//        op, err = c_lro.WaitOperation(ctx, &longrunning.WaitOperationRequest{
//                Name: opName,
//        })
//        if err != nil {
//                panic(err)
//        }
//        fmt.Printf("%v\n\n", op)
//}

func exec_dut_command() {
        conn, err := grpc.Dial(addr, grpc.WithInsecure())
        if err != nil {
                panic(err)
        }
        defer conn.Close()
        c := tls.NewCommonClient(conn)
        ctx := context.Background()
        req := tls.ExecDutCommandRequest{
                Name:    dutName,
                Command: "touch",
                Args:    []string{"/tmp/helloworld"},
        }
        stream, err := c.ExecDutCommand(ctx, &req)
        if err != nil {
                fmt.Println(err)
                panic("RPC error")
        }
        // Handle stream in various ways.
        _ = stream
        var exitInfo *tls.ExecDutCommandResponse_ExitInfo
readStream:
        for {
                resp, err := stream.Recv()
                switch err {
                case nil:
                        if v := resp.GetExitInfo(); v != nil {
                                exitInfo = v
                        }
                case io.EOF:
                        break readStream
                default:
                        fmt.Println(err)
                        panic("RPC error 2")
                }
        }
        if exitInfo.GetStatus() != 0 {
                fmt.Println("status is: ", exitInfo.GetStatus())
                panic("command failed")
        }
        fmt.Println("good")
}

func get_op() {
        conn, err := grpc.Dial(addr, grpc.WithInsecure())
        if err != nil {
                panic(err)
        }
        defer conn.Close()
        ctx := context.Background()

        c_lro := longrunning.NewOperationsClient(conn)
        op, err := c_lro.GetOperation(ctx, &longrunning.GetOperationRequest{
                Name: opName,
        })
        if err != nil {
                panic(err)
        }
        fmt.Printf("%v", op)
        fmt.Println("good")
        fmt.Println("")
}

func main() {
        provision()
}
