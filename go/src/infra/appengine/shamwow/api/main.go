package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"cloud.google.com/go/spanner"
	//database "cloud.google.com/go/spanner/admin/database/apiv1"
	"github.com/google/uuid"
	"golang.org/x/net/context"

	// gae "go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/flex"
	"go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/isolated"
	"go.chromium.org/luci/common/isolatedclient"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"

	//"go.chromium.org/gae/impl/cloud"

	pb "infra/appengine/shamwow/api/testresults"
)

var (
	serverAddr = flag.String("server", "localhost:8080", "The server address")
	spannerDB  = "projects/shamwow-191817/instances/test-instance/databases/testresults"
)

type apiServer struct {
}

func getAuthClient(c context.Context) (*http.Client, error) {
	t, err := auth.GetRPCTransport(c, auth.AsSelf)
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: t}, nil
}

func (s *apiServer) Collect(ctx context.Context, req *pb.CollectTestResultsRequest) (*pb.CollectTestResultsResponse, error) {
	logging.Infof(ctx, "received Collect call")
	client, err := getAuthClient(ctx)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "got auth client: %#v", client)
	swarmingClient, err := swarming.New(client)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "got swarming client: %#v", swarmingClient)
	swarmingClient.BasePath = "https://chromium-swarm.appspot.com/api/swarming/v1/"

	call := swarmingClient.Task.Result(req.TaskId)
	logging.Infof(ctx, "calling Task.Reqest: %#v", call)
	result, err := call.Do()
	if err != nil {
		return nil, err
	}

	fmt.Printf("result: %#v\n", result)

	for _, tag := range result.Tags {
		logging.Infof(ctx, "tag: %#v", tag)
	}

	// SwarmingRpcStringListPair
	for _, dim := range result.BotDimensions {
		logging.Infof(ctx, "dim: %#v", dim)
	}

	// string
	for _, childID := range result.ChildrenTaskIds {
		logging.Infof(ctx, "child ID: %#v", childID)
	}

	attempt := result.TryNumber
	logging.Infof(ctx, "attempt: %d", attempt)

	outputs := result.OutputsRef
	if outputs != nil {
		logging.Infof(ctx, "outputs: %q %q %q", outputs.Isolated, outputs.Isolatedserver, outputs.Namespace)
		var rFn retry.Factory
		isolatedClient := isolatedclient.New(nil, client, outputs.Isolatedserver, outputs.Namespace, rFn, nil)
		digest := isolated.HexDigest(outputs.Isolated)
		dest := &bytes.Buffer{}
		if err := isolatedClient.Fetch(ctx, digest, dest); err != nil {
			logging.Errorf(ctx, "error fetching isolated: %+v", err)
		}
		logging.Infof(ctx, "read %d  bytes", len(dest.Bytes()))
	}

	return &pb.CollectTestResultsResponse{}, nil
}

func (s *apiServer) Get(ctx context.Context, req *pb.GetTestResultsRequest) (*pb.GetTestResultsResponse, error) {
	return &pb.GetTestResultsResponse{}, nil
}

func (s *apiServer) Put(ctx context.Context, req *pb.PutTestResultsRequest) (*pb.PutTestResultsResponse, error) {
	sclient, err := spanner.NewClient(ctx, spannerDB)
	if err != nil {
		log.Fatal(err)
	}

	rid, err := uuid.NewRandom()
	if err != nil {
		log.Fatal(err)
	}

	ridVal, err := rid.Value()
	if err != nil {
		log.Fatal(err)
	}

	startTime := time.Unix(req.Event.StartTime.GetSeconds(), int64(req.Event.StartTime.GetNanos()))

	m := []*spanner.Mutation{
		spanner.InsertOrUpdate("TestResults",
			[]string{"RunID", "StartTime", "TestName"},
			[]interface{}{ridVal, startTime, req.Event.Run.Name}),
	}

	_, err = sclient.Apply(ctx, m)
	if err != nil {
		log.Fatal(err)
	}

	return &pb.PutTestResultsResponse{}, nil
}

func setContext(c context.Context) router.MiddlewareChain {
	return router.NewMiddlewareChain(
		func(ctx *router.Context, next router.Handler) {
			ctx.Context = c
			next(ctx)
		},
	)
}

func main() {
	flag.Parse()
	ctx := gologger.StdConfig.Use(context.Background())
	//ctx = serverauth.SetConfig(ctx, &serverauth.Config{})

	ctx = flex.ReadOnlyFlex.WithAuth(ctx)
	// pRPC uses httprouter that implements http.Handler.
	r := router.NewWithRootContext(ctx)

	middleware := flex.ReadOnlyFlex.Base()

	apiSvc := &apiServer{}

	// Configure pRPC server.
	var server prpc.Server
	// Getting 403 for everything :/
	//server.Authenticator = prpc.NoAuthentication
	/*
		prpc.RegisterDefaultAuth(&serverauth.Authenticator{
			Methods: []serverauth.Method{
				&gae.OAuth2Method{Scopes: []string{gae.EmailScope}},
			},
		})
	*/

	pb.RegisterTestResultsServer(&server, apiSvc)
	discovery.Enable(&server)

	flex.ReadOnlyFlex.InstallHandlers(r)
	server.InstallHandlers(r, middleware)

	//r.GET("/_ah/health", middleware, healthCheckHandler)

	http.DefaultServeMux.Handle("/", r)

	log.Printf("Server starting")
	log.Fatal(http.ListenAndServe(*serverAddr, nil))
}

func healthCheckHandler(c *router.Context) {
	w := c.Writer
	w.Write([]byte("ok"))
}
