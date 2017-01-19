// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package client

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/context"

	"infra/monitoring/messages"

	"github.com/luci/gae/service/urlfetch"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/grpc/prpc"
	logdog "github.com/luci/luci-go/logdog/api/endpoints/coordinator/logs/v1"
	"github.com/luci/luci-go/logdog/api/logpb"
	milo "github.com/luci/luci-go/milo/api/proto"
)

const (
	buildBotSvcName = "milo.Buildbot"
	logsSvcName     = "logdog.Logs"
	miloHost        = "luci-milo.appspot.com"
	logdogHost      = "luci-logdog.appspot.com"
)

type luciReader struct {
	reader
	miloHost, logdogHost string
}

// NewLUCIReader returns a new reader implementation, which will read data from Milo and LogDog.
func NewLUCIReader(ctx context.Context, miloH, logdogH string) readerType {
	if miloH == "" {
		miloH = miloHost
	}
	if logdogH == "" {
		logdogH = logdogHost
	}
	return &luciReader{
		miloHost:   miloH,
		logdogHost: logdogH,
		reader: reader{
			hc: &trackingHTTPClient{
				c: &http.Client{Transport: urlfetch.Get(ctx)},
			},
			bCache: map[string]*messages.Build{},
		},
	}
}

func (r *luciReader) Build(ctx context.Context, master *messages.MasterLocation, builder string, buildNum int64) (*messages.Build, error) {
	miloClient := &prpc.Client{
		Host: r.miloHost,
		C:    &http.Client{Transport: urlfetch.Get(ctx)},
	}

	req := &milo.BuildbotBuildRequest{Master: master.Name(), Builder: builder, BuildNum: buildNum}
	resp := &milo.BuildbotBuildJSON{}

	if err := miloClient.Call(ctx, buildBotSvcName, "GetBuildbotBuildJSON", req, resp); err != nil {
		logging.Errorf(ctx, "error getting build %s/%s/%d: %v", master.Name(), builder, buildNum, err)
		return nil, err
	}

	build := &messages.Build{}
	if err := json.Unmarshal(resp.Data, build); err != nil {
		return nil, err
	}

	return build, nil
}

func (r *luciReader) LatestBuilds(ctx context.Context, master *messages.MasterLocation, builder string) ([]*messages.Build, error) {
	miloClient := &prpc.Client{
		Host: r.miloHost,
		C:    &http.Client{Transport: urlfetch.Get(ctx)},
	}

	req := &milo.BuildbotBuildsRequest{Master: master.Name(), Builder: builder, IncludeCurrent: true}
	resp := &milo.BuildbotBuildsJSON{}

	if err := miloClient.Call(ctx, buildBotSvcName, "GetBuildbotBuildsJSON", req, resp); err != nil {
		logging.Errorf(ctx, "error getting builds for %s/%s: %v", master.Name(), builder, err)
		return nil, err
	}

	builds := []*messages.Build{}
	for _, data := range resp.Builds {
		build := &messages.Build{}
		if err := json.Unmarshal(data.Data, build); err != nil {
			return nil, err
		}
		builds = append(builds, build)
	}
	return builds, nil
}

func (r *luciReader) BuildExtract(ctx context.Context, master *messages.MasterLocation) (*messages.BuildExtract, error) {
	ctx, cancelFunc := context.WithTimeout(ctx, 60*time.Second)
	defer cancelFunc()

	miloClient := &prpc.Client{
		Host: r.miloHost,
		C:    &http.Client{Transport: urlfetch.Get(ctx)},
	}

	req := &milo.MasterRequest{Name: master.Name()}
	resp := &milo.CompressedMasterJSON{}
	if err := miloClient.Call(ctx, buildBotSvcName, "GetCompressedMasterJSON", req, resp); err != nil {
		logging.Errorf(ctx, "error getting build extract for %s: %v", master.Name(), err)
		return nil, err
	}

	gzbs := bytes.NewBuffer(resp.Data)
	gsr, err := gzip.NewReader(gzbs)
	if err != nil {
		return nil, err
	}

	dec := json.NewDecoder(gsr)
	ret := &messages.BuildExtract{}
	if err := dec.Decode(ret); err != nil {
		return nil, err
	}

	return ret, nil
}

func (r *luciReader) StdioForStep(ctx context.Context, master *messages.MasterLocation, builder, step string, buildNum int64) ([]string, error) {
	// use logdog.GetRequest and logdog.QueryRequest to get the build log.
	ctx, cancelFunc := context.WithTimeout(ctx, 60*time.Second)
	defer cancelFunc()

	logdogClient := &prpc.Client{
		Host: r.logdogHost,
		C:    &http.Client{Transport: urlfetch.Get(ctx)},
	}

	// May need to transform builder string to replace spaces with _s.

	// Paths are of the form /bb/<master name>/<builder name>/<build number>/+/recipes/steps/<step name>..."
	queryReq := &logdog.QueryRequest{
		// Should be derived from Tree, which we don't have here due to the client.Reader interface.
		// However, trying to use Project "chromium.perf" from RPC Explorer returns this error:
		// "Project name is invalid: invalid character at 8 (.)"
		Project: "chromium",
		Path:    fmt.Sprintf("bb/%s/%s/%d/+/recipes/steps/%s/**", master.Name(), builder, buildNum, step),
	}
	queryResp := &logdog.QueryResponse{}
	if err := logdogClient.Call(ctx, logsSvcName, "Query", queryReq, queryResp); err != nil {
		logging.Errorf(ctx, "error getting build extract for %s: %v", master.Name(), err)
		return nil, err
	}

	ret := []string{}
	for _, stream := range queryResp.Streams {
		// Construct *another* rpc to get the actual log output.
		getReq := &logdog.GetRequest{
			Project: "chromium",
			Path:    stream.Path,
		}
		getResp := &logdog.GetResponse{}
		if err := logdogClient.Call(ctx, logsSvcName, "Get", getReq, getResp); err != nil {
			return nil, err
		}
		for _, log := range getResp.Logs {
			content, ok := log.Content.(*logpb.LogEntry_Text)
			if !ok {
				continue
			}
			for _, line := range content.Text.Lines {
				lines := strings.Split(line.Value, line.Delimiter)
				ret = append(ret, lines...)
			}
		}
	}

	return ret, nil
}
