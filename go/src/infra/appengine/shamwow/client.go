package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/net/context"
	//"google.golang.org/grpc"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/grpc/prpc"

	"infra/appengine/shamwow/api/testresults"
)

var (
	taskID     = flag.String("task", "", "The swarming task id")
	serverAddr = flag.String("server", "localhost:8080", "The shamwow server address")
)

func getAuthClient(opts auth.Options) (*http.Client, error) {
	ctx := gologger.StdConfig.Use(context.Background())
	return auth.NewAuthenticator(ctx, auth.OptionalLogin, opts).Client()
}

func main() {
	authFlags := authcli.Flags{}
	defaults := auth.Options{}
	authFlags.Register(flag.CommandLine, defaults)

	flag.Parse()

	ctx := gologger.StdConfig.Use(context.Background())
	opts, err := authFlags.Options()
	if err != nil {
		logging.Errorf(ctx, "getting options for auth flags: %#v", err)
		os.Exit(1)
	}

	logging.Infof(ctx, "getting auth client")
	httpClient, err := getAuthClient(opts)
	logging.Infof(ctx, "client, err: %#v, %#v", httpClient, err)
	if err != nil {
		fmt.Printf("error: %#v\n", err)
		os.Exit(1)
	}

	prpcOpts := prpc.DefaultOptions()
	prpcOpts.Insecure = true
	client := &prpc.Client{
		C:       httpClient,
		Host:    *serverAddr,
		Options: prpcOpts,
	}

	logging.Infof(ctx, "getting testresults client")
	tr := testresults.NewTestResultsPRPCClient(client)
	logging.Infof(ctx, "testresults client: %#v", tr)
	req := &testresults.CollectTestResultsRequest{
		TaskId: *taskID,
	}

	logging.Infof(ctx, "calling Collect")
	resp, err := tr.Collect(ctx, req)
	logging.Infof(ctx, "resp, err: %#v, %#v", resp, err)
	if err != nil {
		fmt.Printf("error: %#v\n", err.Error())
		os.Exit(1)
	}

	fmt.Printf("resp: %#v\n", resp)
}
