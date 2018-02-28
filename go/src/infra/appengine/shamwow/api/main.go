package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/spanner"
	//database "cloud.google.com/go/spanner/admin/database/apiv1"
	"github.com/google/uuid"
	"golang.org/x/net/context"
	"golang.org/x/oauth2/google"
	iamAPI "google.golang.org/api/iam/v1"

	// gae "go.chromium.org/luci/appengine/gaeauth/server"
	gaeauth "go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/flex"
	"go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/gcloud/googleoauth"
	"go.chromium.org/luci/common/isolated"
	"go.chromium.org/luci/common/isolatedclient"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/portal"
	"go.chromium.org/luci/server/router"

	_ "go.chromium.org/gae/service/datastore"

	//"go.chromium.org/gae/impl/cloud"

	pb "infra/appengine/shamwow/api/testresults"
	"infra/appengine/test-results/model"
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
	masterName, builderName, suiteName := "", "", ""
	buildNumber := 0
	for _, tag := range result.Tags {
		logging.Infof(ctx, "tag: %#v", tag)
		parts := strings.Split(tag, ":")
		switch parts[0] {
		case "mastername":
			masterName = parts[1]
		case "buildername":
			builderName = parts[1]
		case "buildnumber":
			buildNumber, err = strconv.Atoi(parts[1])
			if err != nil {
				logging.Errorf(ctx, "couldn't parse build number from %q: %#v", parts[1], err)
			}
		case "name":
			suiteName = parts[1]
		}
	}

	rid, err := uuid.NewRandom()
	if err != nil {
		logging.Errorf(ctx, "creating new uuid for binary exection: %#v", err)
		return nil, err
	}

	beid, err := rid.Value()
	if err != nil {
		logging.Errorf(ctx, "getting value of uuid for binary exection: %#v", err)
		return nil, err
	}

	binaryExecMu := []*spanner.Mutation{
		spanner.InsertOrUpdate("BinaryExecution",
			[]string{"BinaryExecutionId", "BuildId", "BucketName", "BuilderName", "StepName", "Duration", "StartTime", "SwarmingTaskId"},
			// TODO: fix these values, they're fudged since we don't have some of the eventual values we need:
			[]interface{}{beid, buildNumber, masterName, builderName, suiteName, result.Duration, result.StartedTs, result.TaskId},
		),
	}

	if err := applySpannerMutations(ctx, binaryExecMu); err != nil {
		logging.Errorf(ctx, "writing binary exec row: %#v", err)
		return nil, err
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
		buf := &bytes.Buffer{}
		if err := isolatedClient.Fetch(ctx, digest, buf); err != nil {
			logging.Errorf(ctx, "error fetching isolated: %+v", err)
		}
		logging.Infof(ctx, "read %d  bytes", len(buf.Bytes()))

		root := &isolated.Isolated{}
		if err := json.Unmarshal(buf.Bytes(), root); err != nil {
			logging.Errorf(ctx, "unmarshaling isolated: %#v", err)
			return nil, err
		}

		var fullResults isolated.File
		for name := range root.Files {
			if strings.HasSuffix(name, "/full_results.json") || strings.HasSuffix(name, "\\full_results.json") {
				fullResults = root.Files[name]
			}
		}
		logging.Infof(ctx, "full_results.json: %#v", fullResults)
		if fullResults.Size == nil {
			return nil, fmt.Errorf("no full_results.json found")
		}

		trDigest := isolated.HexDigest(fullResults.Digest)
		trBuf := &bytes.Buffer{}
		if err := isolatedClient.Fetch(ctx, trDigest, trBuf); err != nil {
			logging.Errorf(ctx, "error fetching full_results.json: %+v", err)
			return nil, err
		}
		logging.Infof(ctx, "read %d test_results.json bytes", len(trBuf.Bytes()))
		tr := &model.FullResult{}
		if err := json.Unmarshal(trBuf.Bytes(), tr); err != nil {
			logging.Errorf(ctx, "error unmarshaling full_results.json: %#v", err)
			return nil, err
		}

		flatTests := tr.Tests.Flatten("/")
		logging.Infof(ctx, "contains %d test results.", len(flatTests))

		testsMu := mutationsForTests(flatTests, []string{"BinaryExecutionId"}, []interface{}{beid})
		logging.Infof(ctx, "would have made %d inserts", len(testsMu))
		if err := applySpannerMutations(ctx, testsMu); err != nil {
			logging.Errorf(ctx, "writing test result rows: %#v", err)
			return nil, err
		}
	}

	return &pb.CollectTestResultsResponse{}, nil
}

func applySpannerMutations(ctx context.Context, mu []*spanner.Mutation) error {
	sclient, err := spanner.NewClient(ctx, spannerDB)
	if err != nil {
		logging.Errorf(ctx, "getting new spanner client: %#v", err)
		return err
	}

	if _, err := sclient.Apply(ctx, mu); err != nil {
		logging.Errorf(ctx, "applying spanner mutation: %#v", err)
		return err
	}

	return nil
}

func mutationsForTests(tests map[string]*model.FullTestLeaf, commonCols []string, commonVals []interface{}) []*spanner.Mutation {
	ret := []*spanner.Mutation{}
	tCols := []string{"TestName", "Expected", "Actual", "Unexpected", "Duration"}
	tCols = append(tCols, commonCols...)
	for name, t := range tests {
		tVals := []interface{}{
			name,
			t.Expected,
			t.Actual,
			t.Unexpected,
			t.Runtime,
		}
		tVals = append(tVals, commonVals...)
		ret = append(ret, spanner.InsertOrUpdate("TestResults", tCols, tVals))
	}

	return ret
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
	//ctx = flex.WithGlobal(ctx)
	ctx = flex.ReadOnlyFlex.WithAuth(ctx)

	// pRPC uses httprouter that implements http.Handler.
	r := router.NewWithRootContext(ctx)
	flex.ReadOnlyFlex.InstallHandlers(r)

	apiSvc := &apiServer{}

	// Configure pRPC server.
	var server prpc.Server

	pb.RegisterTestResultsServer(&server, apiSvc)
	discovery.Enable(&server)

	middleware := flex.ReadOnlyFlex.Base()
	portal.InstallHandlers(r, middleware, &gaeauth.UsersAPIAuthMethod{})
	server.InstallHandlers(r, middleware)

	http.DefaultServeMux.Handle("/", r)

	ts, err := google.DefaultTokenSource(ctx, iamAPI.CloudPlatformScope)
	logging.Infof(ctx, "ts, err: %#v, %#v", ts, err)

	tok, err := ts.Token()
	if err != nil {
		logging.Errorf(ctx, err.Error())
	}
	info, err := googleoauth.GetTokenInfo(ctx, googleoauth.TokenInfoParams{
		AccessToken: tok.AccessToken,
		Client:      http.DefaultClient,
	})
	logging.Infof(ctx, "info, err: %#v, %#v", info, err)

	log.Printf("Server starting")
	log.Fatal(http.ListenAndServe(*serverAddr, nil))
}

func healthCheckHandler(c *router.Context) {
	w := c.Writer
	w.Write([]byte("ok"))
}
