// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package nlytesyncer

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gogo/protobuf/jsonpb"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// TODO: move it to configs because it is expected to be configured on env level.
// TODO: kill switch flag in config for cron or functionality as we do not want to enable it on prod, only on dev for now.
const (
	nlyteAPIBaseURL  = "https://nlyte-dev.corp.google.com/nlyte"
	nlyteURLTemplate = nlyteAPIBaseURL + "/integration/api/odata"
)

// ToQuery serializes NlyteQueryParams to string type query params
func NlyteQueryParamsToQuery(p *NlyteQueryParams) string {
	output := &url.Values{}

	if filter := p.GetFilter(); filter != "" {
		output.Add("$filter", filter)
	}
	if p.GetCount() {
		output.Add("$count", "true")
	} else {
		output.Add("$count", "false")
	}
	if expand := p.GetExpand(); expand != "" {
		output.Add("$expand", expand)
	}
	if qselect := p.GetSelect(); qselect != "" {
		output.Add("$select", qselect)
	}
	if search := p.GetSearch(); search != "" {
		output.Add("$search", search)
	}
	if skip := p.GetSkip(); skip > 0 {
		output.Add("$skip", fmt.Sprintf("%v", skip))
	}
	if p.GetPageSize() == 0 {
		p.PageSize = 200
	}
	if pagesize := p.GetPageSize(); pagesize != 200 {
		output.Add("page-size", fmt.Sprintf("%v", pagesize))
	}
	if order := p.GetOrder(); order != "" {
		output.Add("$orderby", order)
	}

	return output.Encode()
}

// requestUrlTemplateByTarget creates template query url for the given target.
func requestUrlTemplateByTarget(ctx context.Context, target string) (string, error) {
	switch target {
	case "Assets":
		return nlyteURLTemplate + "/AssetsAndHosts?%s", nil
	case "LastUpdatedTime":
		return nlyteURLTemplate + "/%ss(%s)/RecordModifiedInfo?%s", nil
	default:
		err := errors.New("No matching target for nlyte request url template.")
		logging.Errorf(ctx, err.Error())
		return "", err
	}
}

// fetchByUrl fetches the response OData from the given url
func fetchByUrl(ctx context.Context, url string) (*OData, error) {
	var body OData
	data := new(bytes.Buffer)

	// TODO: issue Get request to Nlyte REST API after acquiring API key from @chanlon
	c := http.Client{}
	res, err := c.Get(url)
	if err != nil {
		err = errors.Annotate(err, "Error with http.Client Get.").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	}

	if _, err := data.ReadFrom(res.Body); err != nil {
		err = errors.Annotate(err, "Error with ReadFrom response body.").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	}

	if err := jsonpb.Unmarshal(data, &body); err != nil {
		err = errors.Annotate(err, "Error unmarshalling response body.").Err()
		logging.Errorf(ctx, err.Error())
		return nil, err
	}

	if body.Count != 0 {
		return &body, nil
	}

	return nil, nil
}
