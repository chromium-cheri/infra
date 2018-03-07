// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/google/uuid"
	"golang.org/x/net/context"

	_ "go.chromium.org/gae/service/datastore"
	gaeauth "go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/flex"
	isolateservice "go.chromium.org/luci/common/api/isolate/isolateservice/v1"
	"go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/isolated"

	"go.chromium.org/luci/common/isolatedclient"
	"go.chromium.org/luci/common/lhttp"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/prpc"
	milo "go.chromium.org/luci/milo/api/proto"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/portal"
	"go.chromium.org/luci/server/router"

	pb "infra/appengine/shamwow/api/testresults"
	"infra/appengine/test-results/model"
)

const (
	// Note that mutation count includes each column of each row.
	// mutation count = row count * columns per row, not just row count.
	maxMutationsPerCommit = 20000
	testResultBatchSize   = maxMutationsPerCommit / 8 // TODO: make this a variable, derived at runtime? This is brittle.
	swarmingTsFmt         = "2006-01-02T03:04:05"
	swarmingBase          = "https://chromium-swarm.appspot.com/api/swarming/v1/"
)

var (
	serverAddr = flag.String("server", ":8080", "The server address")
	spannerDB  = "projects/shamwow-191817/instances/test-instance/databases/testresults"
)

func getAuthClient(ctx context.Context) (*http.Client, error) {
	me := auth.CurrentIdentity(ctx)
	logging.Infof(ctx, "me: %q", string(me))
	// Using this without auth.WithScopes works on local, but fails on GAE.
	// check isolatedclient source to make sure we're asking for the right scopes.
	//t, err := auth.GetRPCTransport(c, auth.AsSelf, auth.WithScopes("https://www.googleapis.com/auth/userinfo.email",
	//	"https://www.googleapis.com/auth/devstorage.read_only"))
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf)
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: t}, nil
}

type apiServer struct{}

func (s *apiServer) fetchSwarmingTaskResult(ctx context.Context, swarmingClient *swarming.Service, taskID string) (*swarming.SwarmingRpcsTaskResult, error) {
	call := swarmingClient.Task.Result(taskID)
	logging.Infof(ctx, "calling Task.Reqest: %#v", call)
	result, err := call.Do()
	if err != nil {
		return nil, err
	}

	return result, nil
}

type binaryExecution struct {
	masterName, builderName, suiteName string
	buildNumber                        int
	buildID                            interface{}
	duration, attempt                  int64
	startTime                          time.Time
}

// TODO:
// - buildbucket info: project, builder name, build ID
// - swarming shard number and number of shards
func (s *apiServer) binaryExecutionFromSwarmingTask(ctx context.Context, result *swarming.SwarmingRpcsTaskResult) (*binaryExecution, error) {
	be := &binaryExecution{}
	for _, tag := range result.Tags {
		logging.Infof(ctx, "tag: %#v", tag)
		parts := strings.Split(tag, ":")
		switch parts[0] {
		case "mastername":
			be.masterName = parts[1]
		case "buildername":
			be.builderName = parts[1]
		case "buildnumber":
			var err error
			be.buildNumber, err = strconv.Atoi(parts[1])
			if err != nil {
				logging.Errorf(ctx, "couldn't parse build number from %q: %#v", parts[1], err)
			}
		case "name":
			be.suiteName = parts[1]
		}
	}

	rid, err := uuid.NewRandom()
	if err != nil {
		logging.Errorf(ctx, "creating new uuid for binary exection: %#v", err)
		return nil, err
	}

	be.buildID, err = rid.Value()
	if err != nil {
		logging.Errorf(ctx, "error getting uuid value: %#v", err)
		return nil, err
	}

	be.startTime, err = time.Parse(swarmingTsFmt, result.StartedTs)
	if err != nil {
		return nil, err
	}

	be.duration = int64(result.Duration)
	be.attempt = result.TryNumber

	return be, nil
}

func (s *apiServer) fetchIsolatedTestResults(ctx context.Context, isolatedClient *isolatedclient.Client, digest isolated.HexDigest) (model.FlatTest, error) {
	buf := &bytes.Buffer{}
	if err := isolatedClient.Fetch(ctx, digest, buf); err != nil {
		logging.Errorf(ctx, "error fetching isolated: %#v", err)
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

	// This 403s on prod, but not locally. This is odd because the
	// previous isolatedClient.Fetch call succeds.
	if err := isolatedClient.Fetch(ctx, trDigest, trBuf); err != nil {
		logging.Errorf(ctx, "error fetching full_results.json for %q, read %#d: %v", fullResults.Digest, len(trBuf.Bytes()), err)
		return nil, err
	}
	logging.Infof(ctx, "read %d test_results.json bytes", len(trBuf.Bytes()))
	tr := &model.FullResult{}
	if err := json.Unmarshal(trBuf.Bytes(), tr); err != nil {
		logging.Errorf(ctx, "error unmarshaling full_results.json: %#v", err)
		return nil, err
	}

	flatTests := tr.Tests.Flatten("/")
	return flatTests, nil
}

func (s *apiServer) writeTestResultsToSpanner() error {
	return nil
}

func (s *apiServer) writeTestResultsToBigQuery() error {
	return nil
}

// Collect is a synchronous call that collects the test result output from a swarming task.
// It should be callable by a pubsub listener who only knows the swarming task ID.
// The swarming task should have been completed and swarming should know its TaskResults.
// Collect should be idempotent.
// This is swarming specific. Should implement either another method, or extra parmaters
// to specify non-swarming details leading to test results on isolate.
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
	swarmingClient.BasePath = swarmingBase

	result, err := s.fetchSwarmingTaskResult(ctx, swarmingClient, req.TaskId)
	if err != nil {
		return nil, err
	}

	fmt.Printf("result: %#v\n", result)
	be, err := s.binaryExecutionFromSwarmingTask(ctx, result)
	if err != nil {
		return nil, err
	}

	// TODO: to get the sharding information, use the master, builder and buildnumber to get the build output from
	// milo. Then in the build record look for the "swarming.summary" logdog link. This contains a big json blob
	// that has all of the test shard swarming tasks.
	// *OR* Just construct the logdog link directly?
	binaryExecMu := []*spanner.Mutation{
		spanner.InsertOrUpdate("BinaryExecution", // add Attempt?
			[]string{"BinaryExecutionId", "BuildId", "BucketName", "BuilderName", "StepName", "Duration", "StartTime", "SwarmingTaskId"},
			// TODO: fix these values, they're fudged since we don't have some of the eventual values we need:
			[]interface{}{be.buildID, be.buildNumber, be.masterName, be.builderName, be.suiteName, be.duration, be.startTime, result.TaskId},
		),
	}

	if err := applySpannerMutations(ctx, binaryExecMu, 1); err != nil {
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

	outputs := result.OutputsRef
	if outputs == nil {
		return nil, fmt.Errorf("no task result OutputsRef")
	}

	logging.Infof(ctx, "outputs: %q %q %q", outputs.Isolated, outputs.Isolatedserver, outputs.Namespace)

	var rFn retry.Factory
	isolatedClient := isolatedclient.New(nil, client, outputs.Isolatedserver, outputs.Namespace, rFn, nil)
	digest := isolated.HexDigest(outputs.Isolated)

	flatTests, err := s.fetchIsolatedTestResults(ctx, isolatedClient, digest)
	if err != nil {
		return nil, err
	}

	logging.Infof(ctx, "contains %d test results.", len(flatTests))

	testsMu := mutationsForTests(flatTests, []string{"BinaryExecutionId"}, []interface{}{be.buildID})
	logging.Infof(ctx, "would have made %d inserts", len(testsMu))
	if err := applySpannerMutations(ctx, testsMu, testResultBatchSize); err != nil {
		logging.Errorf(ctx, "writing test result rows: %#v", err)
		return nil, err
	}

	return &pb.CollectTestResultsResponse{}, nil
}

func applySpannerMutations(ctx context.Context, mu []*spanner.Mutation, batchSize int) error {
	logging.Infof(ctx, "about to try to get spanner client")
	sclient, err := spanner.NewClient(ctx, spannerDB)
	logging.Infof(ctx, "spanner client: %#v", sclient)
	if err != nil {
		logging.Errorf(ctx, "getting new spanner client: %#v", err)
		return err
	}

	for i := 0; i < len(mu); i += batchSize {
		var batch []*spanner.Mutation
		if i+batchSize < len(mu) {
			batch = mu[i : i+batchSize]
		} else {
			batch = mu[i:]
		}
		logging.Infof(ctx, "writing rows %d through %d", i, i+len(batch))
		if _, err := sclient.Apply(ctx, batch); err != nil {
			logging.Errorf(ctx, "applying spanner mutation: %#v", err)
			return err
		}
	}
	return nil
}

func mutationsForTests(tests map[string]*model.FullTestLeaf, commonCols []string, commonVals []interface{}) []*spanner.Mutation {
	ret := []*spanner.Mutation{}
	tCols := []string{"TestName", "Expected", "Actual", "Unexpected", "Duration"}
	tCols = append(tCols, commonCols...)
	for name, t := range tests {
		unexpected := false
		if t.Unexpected != nil {
			unexpected = *t.Unexpected
		}
		runtime := int64(0)
		if t.Runtime != nil {
			runtime = int64(*t.Runtime)
		}

		tVals := []interface{}{
			name,
			strings.Join(t.Expected, " "),
			strings.Join(t.Actual, " "),
			unexpected,
			runtime,
		}
		tVals = append(tVals, commonVals...)
		ret = append(ret, spanner.InsertOrUpdate("TestResult", tCols, tVals))
	}

	return ret
}

func getMiloBuildBotInfo(ctx context.Context, miloClient milo.BuildInfoClient,
	masterName, builderName string, buildNumber int) (*milo.BuildInfoResponse, error) {
	bbInfo, err := miloClient.Get(ctx, &milo.BuildInfoRequest{
		Build: &milo.BuildInfoRequest_Buildbot{
			Buildbot: &milo.BuildInfoRequest_BuildBot{
				MasterName:  masterName,
				BuilderName: builderName,
				BuildNumber: int64(buildNumber),
			},
		},
	})
	if err != nil {
		logging.Errorf(ctx, "failed to get buildbot build info from milo: %q %q %d: %#v", masterName, builderName, buildNumber, err)
		return nil, err
	}

	/*
		mainStep := bbInfo.Step
		for _, step := range mainStep.Substep {
			// if step.Name = "test step I'm looking for" { ... }
		}
	*/
	return bbInfo, nil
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
