// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/util"

	authclient "go.chromium.org/luci/auth"
	"go.chromium.org/luci/server/auth"
)

const (
	hwidEndpoint      = "chromeoshwid-pa.googleapis.com"
	hwidEndpointScope = "https://www.googleapis.com/auth/chromeoshwid"
)

type HWIDClient struct {
	hc *http.Client
}

func InitHWIDClient(ctx context.Context) (*HWIDClient, error) {
	tr, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(authclient.OAuthScopeEmail, hwidEndpointScope))
	if err != nil {
		return nil, err
	}
	return &HWIDClient{
		hc: &http.Client{Transport: tr},
	}, nil
}

func (c *HWIDClient) QueryHWID(ctx context.Context, hwid string) (*ufspb.DutLabel, error) {
	u := &url.URL{
		Scheme: "https",
		Host:   hwidEndpoint,
		Path:   fmt.Sprintf("v2/dutlabel/%s", hwid),
	}
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}
	resp := &ufspb.GetDutLabelResponse{}
	if err := util.ExecuteRequest(ctx, c.hc, req, resp); err != nil {
		return nil, err
	}

	return resp.GetDutLabel(), nil
}

func GetHwidDataV1(ctx context.Context, hwid string) (*ufspb.HwidData, error) {
	var hwidEnt *configuration.HwidDataEntity
	hwidEnt, err := configuration.GetHwidData(ctx, hwid)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	lastUpdated := hwidEnt.Updated
	if now.After(lastUpdated.Add(time.Hour)) {
		hwidEnt, err = cacheHwidData(ctx, hwid)
		if err != nil {
			return nil, err
		}
	}

	data, err := configuration.ParseHwidDataV1(hwidEnt)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func cacheHwidData(ctx context.Context, hwid string) (*configuration.HwidDataEntity, error) {
	hwidClient, err := InitHWIDClient(ctx)
	if err != nil {
		return nil, err
	}

	newData, err := hwidClient.QueryHWID(ctx, hwid)
	if err != nil {
		return nil, err
	}

	resp, err := configuration.UpdateHwidData(ctx, newData, hwid)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
