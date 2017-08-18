// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package client

import (
	"bytes"
	"compress/gzip"
	"encoding/json"

	"golang.org/x/net/context"

	"infra/monitoring/messages"

	"go.chromium.org/luci/common/logging"
	milo "go.chromium.org/luci/milo/api/proto"
)

const (
	buildBotSvcName  = "milo.Buildbot"
	buildInfoSvcName = "milo.BuildInfo"
)

type miloReader struct {
}

// TODO: remove these.
// WithMilo registers a milo client pointed at host.
func WithMilo(c context.Context) context.Context {
	mr := &miloReader{}
	return context.WithValue(c, miloKey, mr)
}

// GetMilo returns the currently registered Milo client, or panics.
func GetMilo(c context.Context) *miloReader {
	v := c.Value(miloKey)
	ret, ok := v.(*miloReader)
	if !ok {
		panic("error reading milo service dependency")
	}
	return ret
}

func (r *miloReader) Build(ctx context.Context, master *messages.MasterLocation, builder string, buildNum int64) (*messages.Build, error) {
	buildbotSvc := GetBuildbot(ctx)
	req := &milo.BuildbotBuildRequest{Master: master.Name(), Builder: builder, BuildNum: buildNum}

	logging.Errorf(ctx, "calling buildbotSvc.GetBuildbotBuildJSON(ctx, req):\nsvc: %+v\nctx: %v\nreq: %+v", buildbotSvc, ctx, req)

	resp, err := buildbotSvc.GetBuildbotBuildJSON(ctx, req)
	logging.Errorf(ctx, "build %s/%s/%d: %v", master.Name(), builder, buildNum, resp)
	if err != nil {
		logging.Errorf(ctx, "error getting build %s/%s/%d: %v", master.Name(), builder, buildNum, err)
		return nil, err
	}

	build := &messages.Build{}
	if err := json.Unmarshal(resp.Data, build); err != nil {
		return nil, err
	}

	logging.Errorf(ctx, "bb data: %s", string(resp.Data))

	stripUnusedFields(build)

	return build, nil
}

func (r *miloReader) GetBuildInfo(ctx context.Context, master *messages.MasterLocation, builder string, buildNum int64) (*milo.BuildInfoResponse, error) {
	buildInfoSvc := GetBuildInfo(ctx)

	req := &milo.BuildInfoRequest{
		Build: &milo.BuildInfoRequest_Buildbot{
			&milo.BuildInfoRequest_BuildBot{
				MasterName:  master.Name(),
				BuilderName: builder,
				BuildNumber: buildNum,
			},
		},
	}

	resp, err := buildInfoSvc.Get(ctx, req)

	if err != nil {
		logging.Errorf(ctx, "error getting buildinfo for %s/%s/%d: %v", master.Name(), builder, buildNum, err)
		return nil, err
	}

	return resp, nil
}

func stripUnusedFields(b *messages.Build) {
	b.Logs = nil

	strippedChanges := []messages.Change{}

	for _, change := range b.SourceStamp.Changes {
		change.Files = nil
		strippedChanges = append(strippedChanges, change)
	}
	b.SourceStamp.Changes = strippedChanges
}

func (r *miloReader) LatestBuilds(ctx context.Context, master *messages.MasterLocation, builder string) ([]*messages.Build, error) {
	buildbotSvc := GetBuildbot(ctx)
	req := &milo.BuildbotBuildsRequest{Master: master.Name(), Builder: builder, IncludeCurrent: true}

	resp, err := buildbotSvc.GetBuildbotBuildsJSON(ctx, req)
	if err != nil {
		logging.Errorf(ctx, "error getting builds %s/%s/%d: %v", master.Name(), builder, err)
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

func (r *miloReader) BuildExtract(ctx context.Context, master *messages.MasterLocation) (*messages.BuildExtract, error) {
	buildbotSvc := GetBuildbot(ctx)
	req := &milo.MasterRequest{Name: master.Name()}
	resp, err := buildbotSvc.GetCompressedMasterJSON(ctx, req)

	if err != nil {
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
