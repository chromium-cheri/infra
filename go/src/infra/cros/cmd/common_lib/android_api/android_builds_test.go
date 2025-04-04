// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androidapi

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestUpdateTestCases_extractBuildNumberFromResponse(t *testing.T) {
	jsonResponse := `{
		"nextPageToken": "MCwxNzI2MTI1MzQzMTI3LCJicnlhLXRydW5rX3N0YWdpbmctdXNlcmRlYnVnIiwxLCIwMDAwMDAwMDAwMDAxMjM1ODIyNSIsImJyeWEtdHJ1bmtfc3RhZ2luZy11c2VyZGVidWci",
		"builds": [
			{
				"buildId": "12358225",
				"target": {}
			}
		]
	}`
	buildNumber, err := extractBuildNumberFromResponse(jsonResponse)
	if err != nil {
		t.Errorf("extractBuildNumberFromResponse() error = %v", err)
	}
	if buildNumber != 12358225 {
		t.Errorf("extractBuildNumberFromResponse() = %v, want %v", buildNumber, "12358225")
	}
}

func TestExtractBuildInfoFromResponse(t *testing.T) {
	tests := []struct {
		name    string
		resp    string
		want    map[string]interface{}
		wantErr bool
	}{
		{
			name:    "valid response",
			resp:    `{"builds": [{"buildId": "123", "branch": "test-branch"}]}`,
			want:    map[string]interface{}{"buildId": "123", "branch": "test-branch"},
			wantErr: false,
		},
		{
			name:    "empty builds array",
			resp:    `{"builds": []}`,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty JSON",
			resp:    ``,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid JSON",
			resp:    `{"builds": [{"buildId": "123"`,
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractBuildInfoFromResponse(tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("extractBuildInfoFromResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("extractBuildInfoFromResponse() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractBuildNumberFromResponse(t *testing.T) {
	tests := []struct {
		name    string
		resp    string
		want    int
		wantErr bool
	}{
		{
			name:    "valid response",
			resp:    `{"builds": [{"buildId": "123"}]}`,
			want:    123,
			wantErr: false,
		},
		{
			name:    "buildId as string",
			resp:    `{"builds": [{"buildId": "456"}]}`,
			want:    456,
			wantErr: false,
		},
		{
			name:    "empty builds array",
			resp:    `{"builds": []}`,
			want:    0,
			wantErr: true,
		},
		{
			name:    "missing buildId field",
			resp:    `{"builds": [{}]}`,
			want:    0,
			wantErr: true,
		},
		{
			name:    "buildId is not a string",
			resp:    `{"builds": [{"buildId": 1011}]}`,
			want:    0,
			wantErr: true,
		},
		{
			name:    "buildId is empty string",
			resp:    `{"builds": [{"buildId": ""}]}`,
			want:    0,
			wantErr: true,
		},
		{
			name:    "buildId is not a number",
			resp:    `{"builds": [{"buildId": "abc"}]}`,
			want:    0,
			wantErr: true,
		},
		{
			name:    "invalid JSON",
			resp:    `{"builds": [{"buildId": "123"`,
			want:    0,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractBuildNumberFromResponse(tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("extractBuildNumberFromResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("extractBuildNumberFromResponse() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractBuildBranchFromResponse(t *testing.T) {
	tests := []struct {
		name    string
		resp    string
		want    string
		wantErr bool
	}{
		{
			name:    "valid response",
			resp:    `{"builds": [{"buildId": "123", "branch": "test-branch"}]}`,
			want:    "test-branch",
			wantErr: false,
		},
		{
			name:    "empty builds array",
			resp:    `{"builds": []}`,
			want:    "",
			wantErr: true,
		},
		{
			name:    "missing branch field",
			resp:    `{"builds": [{"buildId": "456"}]}`,
			want:    "",
			wantErr: true,
		},
		{
			name:    "branch is not a string",
			resp:    `{"builds": [{"buildId": "789", "branch": 123}]}`,
			want:    "",
			wantErr: true,
		},
		{
			name:    "branch is empty string",
			resp:    `{"builds": [{"buildId": "101", "branch": ""}]}`,
			want:    "",
			wantErr: true,
		},
		{
			name:    "invalid JSON",
			resp:    `{"builds": [{"buildId": "123", "branch": "test"`,
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractBuildBranchFromResponse(tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("extractBuildBranchFromResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("extractBuildBranchFromResponse() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetLatestGreenBuildNumber(t *testing.T) {
	tests := []struct {
		name        string
		runType     RunType
		buildsReq   BuildGetRequest
		serverResp  string
		serverCode  int
		want        int
		wantErr     bool
		clientError error
	}{
		{
			name:    "successful retrieval",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildType:   "submitted",
				MaxResults:  "1",
				SortingType: "creationTimestamp",
				Successful:  "true",
				Board:       "brya",
			},
			serverResp: `{"builds": [{"buildId": "12345"}]}`,
			serverCode: 200,
			want:       12345,
			wantErr:    false,
		},
		{
			name:    "API returns error",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildType:   "submitted",
				MaxResults:  "1",
				SortingType: "creationTimestamp",
				Successful:  "true",
				Board:       "brya",
			},
			serverResp: `{"error": "internal server error"}`,
			serverCode: 500,
			want:       0,
			wantErr:    true,
		},
		{
			name:    "empty builds in response",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildType:   "submitted",
				MaxResults:  "1",
				SortingType: "creationTimestamp",
				Successful:  "true",
				Board:       "brya",
			},
			serverResp: `{"builds": []}`,
			serverCode: 200,
			want:       0,
			wantErr:    true,
		},
		{
			name:    "missing buildId in response",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildType:   "submitted",
				MaxResults:  "1",
				SortingType: "creationTimestamp",
				Successful:  "true",
				Board:       "brya",
			},
			serverResp: `{"builds": [{}]}`,
			serverCode: 200,
			want:       0,
			wantErr:    true,
		},
		{
			name:    "invalid buildId format",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildType:   "submitted",
				MaxResults:  "1",
				SortingType: "creationTimestamp",
				Successful:  "true",
				Board:       "brya",
			},
			serverResp: `{"builds": [{"buildId": "abc"}]}`,
			serverCode: 200,
			want:       0,
			wantErr:    true,
		},
	}

	defer func() {
		buildsEndpoint = defaultBuildsEndpoint
	}()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.serverCode)
				_, _ = w.Write([]byte(tt.serverResp))
			}))
			defer server.Close()
			buildsEndpoint = server.URL
			got, err := GetLatestGreenBuildNumber(tt.runType, tt.buildsReq)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetLatestGreenBuildNumber() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetLatestGreenBuildNumber() got = %v, want %v", got, tt.want)
			}
		})
	}
	buildsEndpoint = defaultBuildsEndpoint
}

func TestGetBranchFromBuildID(t *testing.T) {
	tests := []struct {
		name        string
		runType     RunType
		buildsReq   BuildGetRequest
		serverResp  string
		serverCode  int
		want        string
		wantErr     bool
		clientError error
	}{
		{
			name:    "successful retrieval",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildID: "12345",
			},
			serverResp: `{"builds": [{"buildId": "12345", "branch": "test-branch"}]}`,
			serverCode: 200,
			want:       "test-branch",
			wantErr:    false,
		},
		{
			name:    "API returns error",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildID: "12345",
			},
			serverResp: `{"error": "internal server error"}`,
			serverCode: 500,
			want:       "",
			wantErr:    true,
		},
		{
			name:    "empty builds in response",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildID: "12345",
			},
			serverResp: `{"builds": []}`,
			serverCode: 200,
			want:       "",
			wantErr:    true,
		},
		{
			name:    "missing branch in response",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildID: "12345",
			},
			serverResp: `{"builds": [{"buildId": "12345", "branch":""}]}`,
			serverCode: 200,
			want:       "",
			wantErr:    true,
		},
		{
			name:    "branch is not a string",
			runType: Local,
			buildsReq: BuildGetRequest{
				BuildID: "12345",
			},
			serverResp: `{"builds": [{"buildId": "12345", "branch": 123}]}`,
			serverCode: 200,
			want:       "",
			wantErr:    true,
		},
	}

	defer func() {
		buildsEndpoint = defaultBuildsEndpoint
	}()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.serverCode)
				_, _ = w.Write([]byte(tt.serverResp))
			}))
			defer server.Close()
			buildsEndpoint = server.URL
			got, err := GetBranchFromBuildID(tt.runType, tt.buildsReq)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBranchFromBuildID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetBranchFromBuildID() got = %v, want %v", got, tt.want)
			}
		})
	}
	buildsEndpoint = defaultBuildsEndpoint
}
