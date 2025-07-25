// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android_services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"

	"golang.org/x/oauth2/google"

	log "go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	"go.chromium.org/infra/cros/satlab/common/site"
)

// PartnerType extends RunType to implement the behavior for handling partner-specific operations in Android build systems.
type PartnerType struct {
	androidapi.RunType
}

// FetchCredentials retrieves Google Cloud service account credentials using a JSON key file specified by the environment.
func (run *PartnerType) FetchCredentials() (*google.Credentials, error) {
	// Read the service account JSON key file
	jsonData, err := os.ReadFile(site.GetServiceAccountPath())
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}
	creds, err := google.CredentialsFromJSON(context.Background(), jsonData, androidapi.CloudPlatformScope, androidapi.AndroidBuildInternalScope)
	if err != nil {
		return nil, err
	}
	return creds, nil
}

// String returns a string representation of the PartnerType, specifically "partner".
func (run *PartnerType) String() string {
	return "partner"
}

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
	log.Infof(ctx, "request URL: %s", requestURL)
	req, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		e := fmt.Errorf("error creating a GET request: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}
	resp, err := client.Do(req)
	if err != nil {
		e := fmt.Errorf("error making a request %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Infof(ctx, "Error closing response body: %v", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		e := fmt.Errorf("error reading response body: %w", err)
		log.Errorf(ctx, "%s", e.Error())
		return nil, e
	}

	return body, nil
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
