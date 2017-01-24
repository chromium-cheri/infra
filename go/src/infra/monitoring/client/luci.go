// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package client

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"time"

	"golang.org/x/net/context"

	"infra/monitoring/messages"

	"github.com/luci/gae/service/urlfetch"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/grpc/prpc"
	//"github.com/luci/luci-go/logdog/api/logpb"
	"github.com/luci/luci-go/logdog/client/coordinator"
	"github.com/luci/luci-go/logdog/common/types"
	"github.com/luci/luci-go/luci_config/common/cfgtypes"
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

func (r *luciReader) StdioForStep(ctx context.Context, master *messages.MasterLocation, builder, step string, buildNum int64, ldProject, ldPrefix string) ([]string, error) {
	ctx, cancelFunc := context.WithTimeout(ctx, 60*time.Second)
	defer cancelFunc()

	prpcClient := &prpc.Client{
		Host: r.logdogHost,
		C:    &http.Client{Transport: urlfetch.Get(ctx)},
	}

	logdogClient := coordinator.NewClient(prpcClient)

	ret := []string{}

	path := types.StreamName(ldPrefix).AsPathPrefix("recipes").Append("steps").Append(step)

	if err := logdogClient.Query(ctx, cfgtypes.ProjectName(ldProject), string(path), coordinator.QueryOptions{}, func(r *coordinator.LogStream) bool {
		stream := logdogClient.Stream(r.Project, r.Path)
		logs, err := stream.Get(ctx) // TODO: add GetParams?
		if err != nil {
			logging.Errorf(ctx, "error getting logdog stream: %v", err)
		} else {
			for _, log := range logs {
				content := log.GetText()
				if content == nil {
					continue
				}
				for _, line := range content.Lines {
					ret = append(ret, line.Value)
				}
			}
		}
		return true
	}); err != nil {
		logging.Errorf(ctx, "error calling logdog.Query: %v", err)
		return nil, err
	}

	return ret, nil
}
