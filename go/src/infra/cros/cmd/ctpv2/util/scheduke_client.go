// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"bytes"
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"

	"fmt"

	schedukeapi "go.chromium.org/chromiumos/config/go/test/scheduling"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"
)

var SCHEDUKE_PROD = ""
var SCHEDUKE_STAGING = ""

var PROD = "prod"
var STAGING = "staging"

var SCHEDUKE_EXECUTION_ENDPOINT = "/tasks/add"
var SCHEDUKE_GET_EXECUTION_ENDPOINT = "/tasks"

type SchedukeClient struct {
	client  *http.Client
	ctx     context.Context
	baseUrl string
}

func NewSchedukeClient(ctx *context.Context, env string) (*SchedukeClient, error) {
	baseUrl := ""
	if env == PROD {
		baseUrl = SCHEDUKE_PROD
	} else if env == STAGING {
		baseUrl = SCHEDUKE_STAGING
	} else {
		return nil, fmt.Errorf("Env must be oneof '%s' '%s'", PROD, STAGING)
	}

	client := SchedukeClient{ctx: *ctx, baseUrl: baseUrl}
	err := client.setUpHttpClient()
	return &client, err

}

// httpClient returns an HTTP client with authentication set up.
func (s *SchedukeClient) setUpHttpClient() error {
	scope := "TODO"
	o := auth.Options{
		Method: auth.LUCIContextMethod,
		Scopes: []string{
			auth.OAuthScopeEmail,
			scope,
		},
	}
	a := auth.NewAuthenticator(s.ctx, auth.SilentLogin, o)
	c, err := a.Client()
	if err != nil {
		s.client = c
		return nil
	}
	return errors.Annotate(err, "create http client").Err()
}

func (s *SchedukeClient) httpPost(url string, TrReqs *schedukeapi.TaskRequestEvents) (*http.Response, error) {

	data, err := json.Marshal(TrReqs)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	return s.client.Do(req)
}

func (s *SchedukeClient) parseSchedukeRequestResponse(response *http.Response) (*schedukeapi.CreateTaskStatesResponse, error) {
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, errors.Reason("Scheduke server responsonse was not OK: %s", body).Err()
	}
	var result *schedukeapi.CreateTaskStatesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil

}

func (s *SchedukeClient) parseGetIdsResponse(response *http.Response) (*schedukeapi.ReadTaskStatesResponse, error) {
	defer response.Body.Close()

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, errors.Reason("Scheduke server responsonse was not OK: %s", body).Err()
	}
	var result *schedukeapi.ReadTaskStatesResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *SchedukeClient) ScheduleExecution(req *schedukeapi.TaskRequestEvents) (*schedukeapi.CreateTaskStatesResponse, error) {
	endpoint, err := url.JoinPath(s.baseUrl, SCHEDUKE_EXECUTION_ENDPOINT)
	if err != nil {
		return nil, err
	}
	response, err := s.httpPost(endpoint, req)
	if err != nil {
		return nil, err
	}
	return s.parseSchedukeRequestResponse(response)
}

func (s *SchedukeClient) GetBBIDs(ids []string) (*schedukeapi.ReadTaskStatesResponse, error) {
	base := fmt.Sprintf("%s=%s", "ids", strings.Join(ids, ","))

	endpoint, err := url.JoinPath(s.baseUrl, SCHEDUKE_GET_EXECUTION_ENDPOINT, base)
	if err != nil {
		return nil, err
	}
	rsp, err := http.Get(endpoint)
	if err != nil {
		return nil, err
	}
	return s.parseGetIdsResponse(rsp)

}
