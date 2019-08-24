// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildstatus

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	milo_service "go.chromium.org/luci/milo/api/proto"
	"go.chromium.org/luci/server/auth"

	"infra/libs/infraenv"
)

// AuditMiloClient wraps Milo apis that are relevant to audit.
type AuditMiloClient struct {
	BuildInfoClient milo_service.BuildInfoClient
}

// GetBuildInfo gets the details about a specific build via Milo.
//
// From the buildURL a master, builder and build number are extracted and used
// to ask Milo for the build's JSON.
//
// A client with the appropriate authorization is expected in the parameter c.
func (c *AuditMiloClient) GetBuildInfo(ctx context.Context, buildURL string) (*milo_service.BuildInfoResponse, error) {
	m, b, n, err := ParseBuildURL(buildURL)
	if err != nil {
		return nil, err
	}

	req := &milo_service.BuildInfoRequest{
		Build: &milo_service.BuildInfoRequest_Buildbot{
			Buildbot: &milo_service.BuildInfoRequest_BuildBot{
				MasterName: m, BuilderName: b, BuildNumber: int64(n)}}}
	resp, err := c.BuildInfoClient.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// NewAuditMiloClient creates prpc client ready to talk to Milo.
func NewAuditMiloClient(ctx context.Context, authKind auth.RPCAuthorityKind) (*AuditMiloClient, error) {
	// TODO(robertocn): Move this (or something apropos) to luci/milo/api.
	authTransport, err := auth.GetRPCTransport(ctx, authKind)
	if err != nil {
		return nil, err
	}
	options := prpc.DefaultOptions()
	return &AuditMiloClient{milo_service.NewBuildInfoPRPCClient(&prpc.Client{
		Host:    infraenv.ProdMiloHost,
		C:       &http.Client{Transport: authTransport},
		Options: options,
	})}, nil
}

var miloPathRX = regexp.MustCompile(
	`/buildbot/(?P<master>[^/]+)/(?P<builder>[^/]+)/(?P<buildNum>\d+)/?`)

// ParseBuildURL obtains master, builder and build number from the build url.
func ParseBuildURL(rawURL string) (master string, builder string, buildNum int32, err error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return
	}
	m := miloPathRX.FindStringSubmatch(u.Path)
	names := miloPathRX.SubexpNames()
	if len(m) < len(names) || m == nil {
		err = errors.Reason("The path given does not match the expected format. %s", u.Path).Err()
		return
	}
	parts := map[string]string{}
	for i, name := range names {
		if i != 0 {
			parts[name] = m[i]
		}
	}
	master, hasMaster := parts["master"]
	builder, hasBuilder := parts["builder"]
	buildNumS, hasBuildNum := parts["buildNum"]
	if !(hasMaster && hasBuilder && hasBuildNum) {
		err = errors.Reason("The path given does not match the expected format. %s", u.Path).Err()
		return
	}
	buildNumI, err := strconv.Atoi(buildNumS)
	if err != nil {
		return
	}
	buildNum = int32(buildNumI)
	return
}
