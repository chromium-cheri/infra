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

// formTestModulesURLAPIURL generates a URL to fetch the test modules list based on the provided request parameters.
func formTestModulesURLAPIURL(req TestModulesGetRequest) string {
	return fmt.Sprintf(testModulesURLEndpoint, req.BuildID, req.Target, req.Suite)
}

var moduleRegexp = regexp.MustCompile("[^/]*/([^.]*).config")

// listTestModules fetches and parses a list of test module names from a zipped file returned by a remote API.
func listTestModules(ctx context.Context, client *http.Client, testModulesReq TestModulesGetRequest) ([]string, error) {
	requestURL := formTestModulesURLAPIURL(testModulesReq)
	resp, err := makeRequest(ctx, client, requestURL)
	if err != nil {
		return nil, err
	}

	reader, err := zip.NewReader(bytes.NewReader(resp), int64(len(resp)))
	if err != nil {
		return nil, fmt.Errorf("failed to open zip archive from response for %q: %w", requestURL, err)
	}
	filename := fmt.Sprintf("android-%s-tests_list", testModulesReq.Suite)

	var b []byte
	for _, file := range reader.File {
		if file.Name == filename {
			rc, err := file.Open()
			if err != nil {
				return nil, fmt.Errorf("failed to open entry %q in zip archive: %w", filename, err)
			}
			defer rc.Close()

			b, err = io.ReadAll(rc)
			if err != nil {
				return nil, fmt.Errorf("failed to read content of %q in zip archive: %w", filename, err)
			}
			break
		}
	}

	if b == nil {
		return nil, fmt.Errorf("empty test modules: %s", filename)
	}

	var res []string

	rawModules := strings.Split(string(b), "\n")
	for _, line := range rawModules {
		matches := moduleRegexp.FindStringSubmatch(line)
		log.Infof(ctx, "module regexp matches: %v\n", matches)
		if len(matches) > 1 {
			res = append(res, matches[1])
		}
	}

	return res, nil
}

// ListTestModules retrieves a list of test module names from Android build artifacts based on the provided request criteria.
// It uses the Android One Platform API to fetch the required data and parses it to return the test modules.
// If the operation fails, it returns an error describing the issue.
func ListTestModules(ctx context.Context, req TestModulesGetRequest) ([]string, error) {
	rt := &PartnerType{}
	httpClient, err := androidapi.GetAndroidOnePlatformClient(rt)
	if err != nil {
		e := fmt.Errorf("failed to create HTTP client: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	return listTestModules(ctx, httpClient, req)
}
