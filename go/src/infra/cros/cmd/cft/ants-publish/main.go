// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/test/util/helpers"
	"go.chromium.org/chromiumos/test/util/portdiscovery"
)

const (
	defaultRootPath = "/tmp/ants-publish"
	defaultPort     = 8020
)

type InputRequest struct {
	invocationID string
	logPath      string
	port         int
}

func NewServer(ctx context.Context, logger *log.Logger) *Server {
	return &Server{
		logger: logger,
	}
}

func main() {
	fs := flag.NewFlagSet("Run ants publish", flag.ExitOnError)

	req := &InputRequest{}
	fs.StringVar(&req.invocationID, "invocation-id", "", "Invocation Id for this run")
	fs.StringVar(&req.logPath, "log-path", defaultRootPath, fmt.Sprintf("Path to record logs. Default value is %s", defaultRootPath))
	fs.IntVar(&req.port, "port", defaultPort, fmt.Sprintf("Specify the port for the server. Default value %d.", defaultPort))

	fs.Parse(os.Args[1:])
	// Configure log file
	logFile, err := helpers.CreateLogFile(req.logPath)
	if err != nil {
		log.Fatalln("Failed to create log file", err)
		os.Exit(2)
	}
	defer logFile.Close()
	logger := helpers.NewLogger(logFile)

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", req.port))
	if err != nil {
		logger.Fatalln("Failed to create a net listener: ", err)
		os.Exit(2)
	}
	logger.Println("Starting Service on port ", req.port)

	publishServer := NewServer(context.Background(), logger)

	// Write port number to ~/.cftmeta for go/cft-port-discovery
	err = portdiscovery.WriteServiceMetadata("cros-hpt", l.Addr().String(), logger)
	if err != nil {
		logger.Println("Warning: error when writing to metadata file: ", err)
	}
	grpcServer := grpc.NewServer()
	api.RegisterGenericServiceServer(grpcServer, publishServer)
	err = grpcServer.Serve(l)
	if err != nil {
		logger.Fatalln("Failed to initialize server: ", err)
		os.Exit(2)
	}

	os.Exit(0)
}
