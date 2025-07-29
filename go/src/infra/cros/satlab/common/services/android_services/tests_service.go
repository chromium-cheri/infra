// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android_services

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	log "go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
)

type TestModulesGetRequest struct {
	BuildID string
	Target  string
	Suite   string
}

const (
	testModulesURLEndpoint = "https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds/%s/%s/attempts/latest/artifacts/android-%s-tests_list.zip/url"
)

func formTestModulesURLAPIURL(req TestModulesGetRequest) string {
	return fmt.Sprintf(testModulesURLEndpoint, req.BuildID, req.Target, req.Suite)
}

func listTestModules(ctx context.Context, client *http.Client, testModulesReq TestModulesGetRequest) ([]byte, error) {
	requestURL := formTestModulesURLAPIURL(testModulesReq)
	resp, err := makeRequest(ctx, client, requestURL)
	if err != nil {
		return nil, err
	}

	reader, err := zip.NewReader(bytes.NewReader(resp), int64(len(resp)))
	if err != nil {
		return nil, err
	}
	filename := fmt.Sprintf("android-%s-tests_list", testModulesReq.Suite)

	for _, file := range reader.File {
		if file.Name == filename {
			rc, err := file.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			return io.ReadAll(rc)
		}
	}

	return nil, fmt.Errorf("can't find the filename: %s on the zip file url: %s", filename, requestURL)
}

var moduleRegexp = regexp.MustCompile("[^/]*/([^.]*).config")

func ListTestModules(ctx context.Context, req TestModulesGetRequest) ([]string, error) {
	rt := &PartnerType{}
	httpClient, err := androidapi.GetAndroidOnePlatformClient(rt)
	if err != nil {
		e := fmt.Errorf("failed to create HTTP client: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	resp, err := listTestModules(ctx, httpClient, req)
	if err != nil {
		return nil, err
	}

	var res []string

	rawModules := strings.Split(string(resp), "\n")
	for _, line := range rawModules {
		matches := moduleRegexp.FindStringSubmatch(line)
		log.Infof(ctx, "module regexp matches: %v\n", matches)
		if len(matches) > 1 {
			res = append(res, matches[1])
		}
	}

	return res, nil
}
