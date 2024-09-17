// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Pacakge ants is a client for android build api
package ants

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/compute/metadata"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	abInternalScope           = "https://www.googleapis.com/auth/androidbuild.internal"
	cloudPlatformScope        = "https://www.googleapis.com/auth/cloud-platform"
	abRoot                    = "https://androidbuildinternal.googleapis.com/android/internal/build/v3"
	abBuildsEndpoint          = abRoot + "/builds"
	gceServiceAccountJSONPath = "/creds/service_accounts/service-account-chromeos.json"
	localCredsPath            = ".config/gcloud/application_default_credentials.json"
	timeout                   = 100 * time.Second
)

type ABClient struct {
	client *http.Client
	log    *log.Logger
}

func NewAndroidBuildClient(homeDir string, log *log.Logger) (*ABClient, error) {
	creds, err := fetchCredentials(homeDir)
	if err != nil {
		return nil, fmt.Errorf("error fetching credentials: %w", err)
	}

	client, err := newClient(&creds.TokenSource, timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to create authorized HTTP client: %w", err)
	}
	return &ABClient{client: client, log: log}, nil
}

// fetchCredentials gets the credentials required to access Android one platform apis
func fetchCredentials(homeDir string) (*google.Credentials, error) {
	// Read the service account JSON key file
	var serviceAccountJSONPath string
	if metadata.OnGCE() {
		serviceAccountJSONPath = gceServiceAccountJSONPath
	} else {
		if !strings.HasSuffix(homeDir, "/") {
			homeDir = homeDir + "/"
		}
		serviceAccountJSONPath = homeDir + localCredsPath
	}
	jsonData, err := os.ReadFile(serviceAccountJSONPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}
	creds, err := google.CredentialsFromJSON(context.Background(), jsonData, cloudPlatformScope, abInternalScope)
	if err != nil {
		return nil, err
	}
	return creds, nil
}

// newClient creates an authorized HTTP client with OAuth2 credentials.
func newClient(credentials *oauth2.TokenSource, timeout time.Duration) (*http.Client, error) {
	client := &http.Client{
		Timeout: timeout,
		Transport: &oauth2.Transport{
			Source: *credentials,
			Base:   &http.Transport{},
		},
	}
	return client, nil
}

// GetBuildInformation makes a get request to the builds api.
func (ab *ABClient) GetBuildInformation(queryParams map[string]string) (*http.Response, error) {
	requestURL, err := ab.buildsURL(queryParams)
	if err != nil {
		return nil, err
	}

	ab.log.Printf("Request URL: %s", requestURL)
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating GET request: %w", err)
	}

	resp, err := ab.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making GET request: %w", err)
	}

	return resp, nil
}

// buildsURL forms a URL to builds api and adds the given query params
func (ab *ABClient) buildsURL(queryParams map[string]string) (string, error) {
	// Parse the base URL
	parsedURL, err := url.Parse(abBuildsEndpoint)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	query := parsedURL.Query()

	// Add query params
	for key, value := range queryParams {
		query.Set(key, value)
	}

	parsedURL.RawQuery = query.Encode()
	return parsedURL.String(), nil
}
