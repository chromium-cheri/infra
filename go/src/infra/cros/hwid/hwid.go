// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hwid

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.chromium.org/luci/common/logging"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/model/configuration"
	"infra/unifiedfleet/app/util"
)

const (
	cacheAge     = time.Hour
	hwidEndpoint = "chromeoshwid-pa.googleapis.com"
)

type Client struct {
	Hc *http.Client
}

type ClientInterface interface {
	QueryHwid(ctx context.Context, hwid string) (*ufspb.DutLabel, error)
	GetHwidDataV1(ctx context.Context, hwid string) (*ufspb.HwidData, error)
}

// QueryHwid takes a hwid string and queries the Hwid server for corresponding
// DutLabels
func (c *Client) QueryHwid(ctx context.Context, hwid string) (*ufspb.DutLabel, error) {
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
	if err := util.ExecuteRequest(ctx, c.Hc, req, resp); err != nil {
		return nil, err
	}

	return resp.GetDutLabel(), nil
}

// GetHwidDataV1 takes an hwid and returns the Sku and Variant in the form of
// HwidData proto. It will attempt to query from the datastore first. If the
// data in the datastore is over an hour old, new data will be queried from HWID
// server and stored.
func (c *Client) GetHwidDataV1(ctx context.Context, hwid string) (*ufspb.HwidData, error) {
	var hwidEnt *configuration.HwidDataEntity
	var hwidEntNew *configuration.HwidDataEntity
	hwidEnt, err := configuration.GetHwidData(ctx, hwid)
	if err != nil && !util.IsNotFoundError(err) {
		return nil, err
	}

	if hwidEnt == nil {
		hwidEntNew, err = c.cacheHwidData(ctx, hwid)
		if err != nil {
			return nil, err
		}
	} else {
		now := time.Now().UTC()
		lastUpdated := hwidEnt.Updated
		if now.After(lastUpdated.Add(cacheAge)) {
			hwidEntNew, err = c.cacheHwidData(ctx, hwid)
			if err != nil {
				logging.Warningf(ctx, "Error querying from HWID server. Falling back to existing HWID data: %s", err)
			}
		}
	}

	if hwidEntNew != nil {
		hwidEnt = hwidEntNew
	}

	data, err := configuration.ParseHwidDataV1(hwidEnt)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// cacheHwidData queries the hwid server with an hwid and stores the results
// into the UFS datastore.
func (c *Client) cacheHwidData(ctx context.Context, hwid string) (*configuration.HwidDataEntity, error) {
	newData, err := c.QueryHwid(ctx, hwid)
	if err != nil {
		return nil, err
	}

	resp, err := configuration.UpdateHwidData(ctx, newData, hwid)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
