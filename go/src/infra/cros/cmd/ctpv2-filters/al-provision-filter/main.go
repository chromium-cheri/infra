// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/user"
	"strconv"
	"time"

	"cloud.google.com/go/compute/metadata"
	"go.chromium.org/chromiumos/config/go/test/api"
	server "go.chromium.org/chromiumos/test/ctpv2/common/server_template"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	binName                            = "al-provision-filter"
	androidBuildInternalScope          = "https://www.googleapis.com/auth/androidbuild.internal"
	cloudPlatformScope                 = "https://www.googleapis.com/auth/cloud-platform"
	androidBuildInternalBuildsEndpoint = "https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds"
	gceServiceAccountJSONPath          = "/creds/service_accounts/service-account-chromeos.json"
)

// buildListAPIRequest captures get request query params.
type buildListAPIRequest struct {
	target      string
	branch      string
	buildType   string
	status      string
	maxResults  int
	sortingType string
}

func guessUnixHomeDir() string {
	if v := os.Getenv("HOME"); v != "" {
		return v
	}
	// Else, fall back to user.Current:
	if u, err := user.Current(); err == nil {
		return u.HomeDir
	}
	return ""
}

// fetchCredentials fetched the credentials required to access Andoif one platform apis
func fetchCredentials(log *log.Logger) (*google.Credentials, error) {
	// Read the service account JSON key file
	var serviceAccountJSONPath string
	if metadata.OnGCE() {
		serviceAccountJSONPath = gceServiceAccountJSONPath
	} else {
		serviceAccountJSONPath = guessUnixHomeDir() + ".config/gcloud/application_default_credentials.json"
	}
	jsonData, err := os.ReadFile(serviceAccountJSONPath)
	if err != nil {
		log.Fatalf("Failed to read key file: %v", err)
	}
	creds, err := google.CredentialsFromJSON(context.Background(), jsonData, cloudPlatformScope, androidBuildInternalScope)
	if err != nil {
		return nil, err
		// log.Printf("Error loading credentials: %s\n", err)
	}
	return creds, nil
}

// getAuthorizedHTTP creates an authorized HTTP client with OAuth2 credentials.
func getAuthorizedHTTP(credentials *oauth2.TokenSource, timeout time.Duration) (*http.Client, error) {
	client := &http.Client{
		Timeout: timeout,
		Transport: &oauth2.Transport{
			Source: *credentials,
			Base:   &http.Transport{},
		},
	}
	return client, nil
}

// formURL forms a URL with the given base URL and query parameters
func formURLForBuildAPI() (string, error) {
	// should return like https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds?buildType=submitted&branch=git_main-al-dev&maxResults=1&sortingType=creationTimestamp&successful=true&target=brya-trunk_staging-userdebug
	// Parse the base URL
	parsedURL, err := url.Parse(androidBuildInternalBuildsEndpoint)
	if err != nil {
		return "", fmt.Errorf("Invalid base URL: %w", err)
	}
	query := parsedURL.Query()

	queryParams := map[string]string{
		"buildType":   "submitted",
		"branch":      "git_main-al-dev",
		"maxResults":  "1",
		"sortingType": "creationTimestamp",
		"successful":  "true",
		"target":      "brya-trunk_staging-userdebug",
	}

	// Add query params
	for key, value := range queryParams {
		query.Set(key, value)
	}

	parsedURL.RawQuery = query.Encode()

	return parsedURL.String(), nil
}

// getResponseFromAndroidBuildAPI makes a GET call to the Android API endpoint.
func getResponseFromAndroidBuildAPI(client *http.Client, log *log.Logger) (string, error) {
	requestURL, err := formURLForBuildAPI()
	if err != nil {
		return "", fmt.Errorf("Error forming URL: %v", err)
	}
	log.Printf("Request URL: %s", requestURL)
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return "", fmt.Errorf("Error creating GET request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Error making GET request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
	}

	log.Println("Response Status:", resp.Status)
	log.Println("Response Body:", string(body))
	return string(body), nil
}

// extractBuildNumberFromResponse extracts the build number from the JSON response.
func extractBuildNumberFromResponse(resp string) (int, error) {
	var result map[string]interface{}

	// Parse the JSON string into the map
	err := json.Unmarshal([]byte(resp), &result)
	if err != nil {
		return 0, fmt.Errorf("Error parsing JSON: %v", err)
	}

	// Check if the "builds" field exists and is an array
	builds, ok := result["builds"].([]interface{})
	if !ok || len(builds) == 0 {
		return 0, fmt.Errorf("Error: 'builds' field is missing or empty")
	}

	// Fetch the first build and cast it to a map
	buildInfo, ok := builds[0].(map[string]interface{})
	if !ok {
		return 0, fmt.Errorf("Error: Unable to parse build information")
	}

	// Extract the build number and assert it as a float64
	buildIDStr, ok := buildInfo["buildId"].(string)
	if !ok {
		return 0, fmt.Errorf("Error: Unable to find or parse 'buildId'")
	}

	// Convert the buildId from string to int
	buildID, err := strconv.Atoi(buildIDStr)
	if err != nil {
		return 0, fmt.Errorf("Error converting 'buildId' to int: %v", err)
	}

	// Return the buildId as an int
	return buildID, nil
}

// GetLatestGreenBuildNumber calls the android one platform api to get latest build version
func GetLatestGreenBuildNumber(log *log.Logger) (int, error) {
	creds, err := fetchCredentials(log)
	if err != nil {
		return 0, fmt.Errorf("Error fetching credentials: %v", err)
	}
	httpClient, err := getAuthorizedHTTP(&creds.TokenSource, 100*time.Second)
	if err != nil {
		return 0, fmt.Errorf("Failed to create authorized HTTP client: %v", err)
	}
	resp, err := getResponseFromAndroidBuildAPI(httpClient, log)
	if err != nil {
		return 0, fmt.Errorf("Failed to get response from api: %v", err)
	}
	buildNumber, err := extractBuildNumberFromResponse(resp)
	if err != nil {
		return 0, fmt.Errorf("Failed to extract build number from response: %v", err)
	}
	return buildNumber, nil

}

func executor(req *api.InternalTestplan, log *log.Logger) (*api.InternalTestplan, error) {
	latestGreenBuild, err := GetLatestGreenBuildNumber(log)
	if err != nil {
		log.Printf("Error getting latest green build number: %v", err)
		return req, nil
	}
	log.Printf("Latest green build number: %d\n", latestGreenBuild)
	// TODO: update internal test plan accordingly
	return req, nil

}

func main() {
	err := server.Server(executor, binName)
	if err != nil {
		os.Exit(2)
	}

	os.Exit(0)
}
