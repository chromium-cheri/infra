// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androidapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
)

const (
	defaultBuildsEndpoint = "https://androidbuildinternal.googleapis.com/android/internal/build/v3/builds"
	targetType            = "-trunk_staging-userdebug"
)

// Added this for the purpose of unittest coverage
var buildsEndpoint = defaultBuildsEndpoint

// BuildGetRequest defines get request params for builds endpoint
type BuildGetRequest struct {
	BuildID            string
	BuildType          string
	Branch             string
	MaxResults         string
	SortingType        string
	Successful         string
	Board              string
	BuildAttemptStatus string
}

// Define the function signature as a type to for the purpose of unittest coverage
type GetLatestGreenBuildNumberFunc func(rt RunType, buildsReq BuildGetRequest) (int, error)
type GetBranchFromBuildIDFunc func(rt RunType, buildsReq BuildGetRequest) (string, error)

// Declare a package-level variable holding the function
var GetLatestGreenBuildNumberVar GetLatestGreenBuildNumberFunc
var GetBranchFromBuildIDVar GetBranchFromBuildIDFunc

func init() {
	GetLatestGreenBuildNumberVar = defaultGetLatestGreenBuildNumber
	GetBranchFromBuildIDVar = defaultGetBranchFromBuildID

}

// formURL forms a URL with the given base URL and query parameters
func formURLForBuildAPI(req BuildGetRequest) (string, error) {
	// Parse the base URL
	parsedURL, err := url.Parse(buildsEndpoint)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	query := parsedURL.Query()

	queryParams := map[string]string{
		"buildType":          req.BuildType,
		"maxResults":         req.MaxResults,
		"sortingType":        req.SortingType,
		"successful":         req.Successful,
		"target":             req.Board + targetType,
		"buildAttemptStatus": req.BuildAttemptStatus,
	}
	// Make sure the request params values are non-empty, otherwise server throws error.
	if req.BuildID != "" {
		queryParams["buildId"] = req.BuildID
	}
	if req.Branch != "" {
		queryParams["branch"] = req.Branch
	}

	// Add query params
	for key, value := range queryParams {
		query.Set(key, value)
	}

	parsedURL.RawQuery = query.Encode()

	return parsedURL.String(), nil
}

// getResponseFromAndroidBuildAPI makes a GET call to the Android API endpoint.
func getResponseFromAndroidBuildAPI(buildsReq BuildGetRequest, client *http.Client, rt RunType) (string, error) {

	requestURL, err := formURLForBuildAPI(buildsReq)
	if err != nil {
		return "", fmt.Errorf("error forming URL: %w", err)
	}
	log.Printf("Request URL: %s", requestURL)
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return "", fmt.Errorf("error creating GET request: %w", err)
	}
	// required for local run only
	if rt == Local {
		req.Header.Set("x-goog-user-project", "chromeos-bot")

	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error making GET request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("Error closing response body: %v", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response body: %w", err)
	}

	return string(body), nil
}

// extractBuildInfoFromResponse extracts information about the first build from the JSON response.
func extractBuildInfoFromResponse(resp string) (map[string]interface{}, error) {
	var result map[string]interface{}

	// Parse the JSON string into the map
	err := json.Unmarshal([]byte(resp), &result)
	if err != nil {
		return nil, fmt.Errorf("error parsing JSON: %w", err)
	}

	// Check if the "builds" field exists and is a non-empty array
	builds, ok := result["builds"].([]interface{})
	if !ok || len(builds) == 0 {
		return nil, fmt.Errorf("'builds' field is missing or empty")
	}

	// Fetch the first build and cast it to a map
	buildInfo, ok := builds[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unable to parse build information")
	}

	return buildInfo, nil
}

// extractBuildNumberFromResponse extracts the build number from the JSON response.
func extractBuildNumberFromResponse(resp string) (int, error) {
	buildInfo, err := extractBuildInfoFromResponse(resp)
	if err != nil {
		return 0, err
	}

	// Extract the build number and assert it as a string
	buildIDStr, ok := buildInfo["buildId"].(string)
	if !ok || buildIDStr == "" {
		return 0, fmt.Errorf("unable to find or parse 'buildId' or 'buildId' is empty")
	}

	// Convert the buildId from string to int
	buildID, err := strconv.Atoi(buildIDStr)
	if err != nil {
		return 0, fmt.Errorf("error converting 'buildId' to int: %w", err)
	}

	return buildID, nil
}

// extractBuildBranchFromResponse extracts the build branch from the JSON response.
func extractBuildBranchFromResponse(resp string) (string, error) {
	buildInfo, err := extractBuildInfoFromResponse(resp)
	if err != nil {
		return "", err
	}

	// Extract the branch and assert it as a string
	branchStr, ok := buildInfo["branch"].(string)
	if !ok || branchStr == "" {
		return "", fmt.Errorf("unable to find or parse 'branch' or 'branch' is empty")
	}

	return branchStr, nil
}

// getResponseFromAndroidBuildAPI calls the underlying API to get the response.
func getBuildInfoResponse(rt RunType, buildsReq BuildGetRequest) (string, error) {
	httpClient, err := GetAndroidOnePlatformClient(rt)
	if err != nil {
		return "", fmt.Errorf("failed to create HTTP client: %w", err)
	}

	return getResponseFromAndroidBuildAPI(buildsReq, httpClient, rt)
}

// defaultGetLatestGreenBuildNumber calls the android one platform api to get latest build version
func defaultGetLatestGreenBuildNumber(rt RunType, buildsReq BuildGetRequest) (int, error) {
	resp, err := getBuildInfoResponse(rt, buildsReq)
	if err != nil {
		return 0, fmt.Errorf("failed to get response from api: %w", err)
	}

	buildNumber, err := extractBuildNumberFromResponse(resp)
	if err != nil {
		return 0, fmt.Errorf("failed to extract build number from response: %w", err)
	}

	return buildNumber, nil
}

// GetLatestGreenBuildNumber is wrapper to get latest build version
func GetLatestGreenBuildNumber(rt RunType, buildsReq BuildGetRequest) (int, error) {
	//Call the implementation defined in defaultGetLatestGreenBuildNumber
	return GetLatestGreenBuildNumberVar(rt, buildsReq)
}

// defaultGetBranchFromBuildID calls the android one platform api to get branch for given build Id.
func defaultGetBranchFromBuildID(rt RunType, buildsReq BuildGetRequest) (string, error) {
	resp, err := getBuildInfoResponse(rt, buildsReq)
	if err != nil {
		return "", fmt.Errorf("failed to get response from api: %w", err)
	}

	branch, err := extractBuildBranchFromResponse(resp)
	if err != nil {
		return "", fmt.Errorf("failed to extract branch from response: %w", err)
	}

	return branch, nil
}

// GetBranchFromBuildID wrapper to  get branch for given build Id.
func GetBranchFromBuildID(rt RunType, buildsReq BuildGetRequest) (string, error) {
	//Call the implementation defined in defaultGetBranchFromBuildID
	return GetBranchFromBuildIDVar(rt, buildsReq)
}
