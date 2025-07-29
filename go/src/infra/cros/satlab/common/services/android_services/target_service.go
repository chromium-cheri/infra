// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android_services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	log "go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
)

type TargetGetRequest struct {
	Branch string
}

const (
	targetsEndpoint = "https://androidbuildinternal.googleapis.com/android/internal/build/v3/branches/%s/targets"
)

func formTargetAPIURL(req TargetGetRequest) string {
	return fmt.Sprintf(targetsEndpoint, req.Branch)
}

func listTargets(ctx context.Context, client *http.Client, targetReq TargetGetRequest) ([]byte, error) {
	requestURL := formTargetAPIURL(targetReq)
	return makeRequest(ctx, client, requestURL)
}

type targetsGetResponse struct {
	Targets []target `json:"targets"`
}

type target struct {
	Name string `json:"name"`
}

func ListTargets(ctx context.Context, req TargetGetRequest) ([]string, error) {
	rt := &PartnerType{}
	httpClient, err := androidapi.GetAndroidOnePlatformClient(rt)
	if err != nil {
		e := fmt.Errorf("failed to create HTTP client: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	resp, err := listTargets(ctx, httpClient, req)
	if err != nil {
		return nil, err
	}

	var jsonResp targetsGetResponse

	if err := json.Unmarshal(resp, &jsonResp); err != nil {
		e := fmt.Errorf("decoding json failed: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	var res []string

	for _, item := range jsonResp.Targets {
		res = append(res, item.Name)
	}

	return res, nil
}
