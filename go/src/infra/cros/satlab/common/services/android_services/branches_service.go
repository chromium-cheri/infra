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

	log "go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
)

const (
	branchesEndpoint = "https://androidbuildinternal.googleapis.com/android/internal/build/v3/branches"
)

type BranchGetRequest struct {
	Board string
}

// formBranchAPIURL constructs a URL for the branch API using the provided BranchGetRequest parameters.
// Returns the formed URL as a string or an error if the base URL is invalid.
func formBranchAPIURL(req BranchGetRequest) (string, error) {
	parsedURL, err := url.Parse(branchesEndpoint)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	query := parsedURL.Query()

	query.Set("targetProducts", req.Board)

	parsedURL.RawQuery = query.Encode()

	return parsedURL.String(), nil
}

// listBranches retrieves a list of branch names from the branch API using the given context, HTTP client, and request parameters.
// It constructs the API URL using the branch request, performs the API request, and parses the JSON response.
// Returns a slice of branch names or an error if the process fails.
func listBranches(ctx context.Context, client *http.Client, branchReq BranchGetRequest) ([]string, error) {
	requestURL, err := formBranchAPIURL(branchReq)
	if err != nil {
		e := fmt.Errorf("error forming URL: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}
	resp, err := makeRequest(ctx, client, requestURL)
	if err != nil {
		return nil, err
	}
	var jsonResp branchesGetResponse

	if err := json.Unmarshal(resp, &jsonResp); err != nil {
		e := fmt.Errorf("decoding json failed: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	var res []string

	for _, item := range jsonResp.Branches {
		res = append(res, item.Name)
	}

	return res, nil
}

type branchesGetResponse struct {
	Branches []branch `json:"branches"`
}

type branch struct {
	Name string `json:"name"`
}

func ListBranches(ctx context.Context, req BranchGetRequest) ([]string, error) {
	rt := &PartnerType{}
	httpClient, err := androidapi.GetAndroidOnePlatformClient(rt)
	if err != nil {
		e := fmt.Errorf("failed to create HTTP client: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	return listBranches(ctx, httpClient, req)
}
