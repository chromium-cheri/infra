// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android_services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"

	log "go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
)

const (
	suitesEndpoint = "https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds/%s/%s/attempts/latest/artifacts"
)

type SuiteGetRequest struct {
	BuildID string
	Target  string

	NameRegexp string
}

func formSuiteAPIURL(req SuiteGetRequest) (string, error) {
	link := fmt.Sprintf(suitesEndpoint, req.BuildID, req.Target)
	parsedURL, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	query := parsedURL.Query()

	query.Set("nameRegexp", req.NameRegexp)

	parsedURL.RawQuery = query.Encode()

	return parsedURL.String(), nil
}

func listSuites(ctx context.Context, client *http.Client, suiteReq SuiteGetRequest) ([]byte, error) {
	requestURL, err := formSuiteAPIURL(suiteReq)
	if err != nil {
		e := fmt.Errorf("error forming URL: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}
	return makeRequest(ctx, client, requestURL)
}

type suiteGetResponse struct {
	Artifacts []artifact `json:"artifacts"`
}

type artifact struct {
	Name string `json:"name"`
}

var suiteRegexp = regexp.MustCompile("android-([^-]+).*")

func ListSuites(ctx context.Context, req SuiteGetRequest) ([]string, error) {
	rt := &PartnerType{}
	httpClient, err := androidapi.GetAndroidOnePlatformClient(rt)
	if err != nil {
		e := fmt.Errorf("failed to create HTTP client: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	resp, err := listSuites(ctx, httpClient, req)
	if err != nil {
		return nil, err
	}
	var jsonResp suiteGetResponse

	if err := json.Unmarshal(resp, &jsonResp); err != nil {
		e := fmt.Errorf("decoding json failed: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	var res []string

	for _, item := range jsonResp.Artifacts {
		name := item.Name

		matches := suiteRegexp.FindStringSubmatch(name)
		log.Infof(ctx, "suite regexp matches: %v\n", matches)
		if len(matches) > 1 {
			res = append(res, matches[1])
		}

	}

	return res, nil
}
