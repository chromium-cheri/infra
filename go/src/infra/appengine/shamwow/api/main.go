package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"cloud.google.com/go/spanner"
	//database "cloud.google.com/go/spanner/admin/database/apiv1"
	"github.com/google/uuid"
	"golang.org/x/net/context"

	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/router"

	pb "infra/appengine/shamwow/api/testresults"
)

var (
	port      = flag.Int("port", 10000, "The server port")
	spannerDB = "projects/shamwow-191817/instances/test-instance/databases/testresults"
)

type apiServer struct {
}

func (s *apiServer) Collect(ctx context.Context, req *pb.CollectTestResultsRequest) (*pb.CollectTestResultsResponse, error) {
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

func main() {

	// pRPC uses httprouter that implements http.Handler.
	r := router.New()

	middleware := router.MiddlewareChain{}

	apiSvc := &apiServer{}

	// Configure pRPC server.
	var server prpc.Server
	server.Authenticator = prpc.NoAuthentication
	pb.RegisterTestResultsServer(&server, apiSvc)
	discovery.Enable(&server)
	server.InstallHandlers(r, middleware)

	r.GET("/_ah/health", middleware, healthCheckHandler)

	http.DefaultServeMux.Handle("/", r)

	log.Printf("Server starting")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	fmt.Fprint(w, "Hello world!")
}

func healthCheckHandler(c *router.Context) {
	w := c.Writer
	w.Write([]byte("ok"))
}
