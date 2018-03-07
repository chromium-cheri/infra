// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"log"
	"net/http"

	"golang.org/x/net/context"

	_ "go.chromium.org/gae/service/datastore"
	gaeauth "go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/flex"

	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/portal"
	"go.chromium.org/luci/server/router"

	pb "infra/appengine/shamwow/api/testresults"
)

var (
	serverAddr = flag.String("server", ":8080", "The server address")
)

type apiServer struct{}

// CollectSwarmingTask is a synchronous call that collects the test result output from a swarming task.
// It should be callable by a pubsub listener who only knows the swarming task ID.
// The swarming task should have been completed and swarming should know its TaskResults.
// Collect should be idempotent.
func (s *apiServer) CollectSwarmingTask(ctx context.Context, req *pb.CollectTestResultsRequest) (*pb.CollectTestResultsResponse, error) {
	return &pb.CollectTestResultsResponse{NumResultsCollected: int64(0)}, nil
}

func main() {
	flag.Parse()
	ctx := gologger.StdConfig.Use(context.Background())
	ctx = flex.WithGlobal(ctx)

	r := router.NewWithRootContext(ctx)

	flex.ReadOnlyFlex.InstallHandlers(r)
	middleware := flex.ReadOnlyFlex.Base()

	portal.InstallHandlers(r, middleware, &gaeauth.UsersAPIAuthMethod{})
	gaeauth.InstallHandlers(r, middleware)

	apiSvc := &apiServer{}
	var server prpc.Server
	pb.RegisterTestResultsServer(&server, apiSvc)
	discovery.Enable(&server)

	server.InstallHandlers(r, middleware)

	r.GET("/readiness_check", middleware, healthCheckHandler)
	r.GET("/liveness_check", middleware, healthCheckHandler)

	http.DefaultServeMux.Handle("/", r)

	log.Printf("Server starting")
	log.Fatal(http.ListenAndServe(*serverAddr, nil))
}

func healthCheckHandler(c *router.Context) {
	w := c.Writer
	w.Write([]byte("ok"))
}
