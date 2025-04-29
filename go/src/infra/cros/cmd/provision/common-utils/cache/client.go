// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cache enables interaction with the cache server.
package cache

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
)

type Client struct {
	cacheServerURL url.URL
}

// Client constructs a client to query the cache server.
func NewClient(serverURL url.URL) (*Client, error) {
	if serverURL.Host == "" {
		return &Client{}, fmt.Errorf("cache server url missing host: %+v", serverURL)
	}
	if serverURL.Scheme == "" {
		return &Client{}, fmt.Errorf("cache server url missing scheme: %+v", serverURL)
	}
	return &Client{cacheServerURL: serverURL}, nil
}

// DownloadABArtifact returns an Android Build artifact from the cache server.
func (client *Client) DownloadABArtifact(buildID, lunchTarget, artifactName string) (string, error) {
	downloadURL := client.cacheServerURL
	downloadURL.Path = filepath.Join("download", "android-build", "builds", buildID, lunchTarget, "attempts", "latest", "artifacts", artifactName)
	log.Println("Downloading Android Build artifact from cache server: ", downloadURL.String())

	httpClient := http.Client{}
	resp, err := httpClient.Get(downloadURL.String())
	if err != nil {
		return "", fmt.Errorf("failed sending GET request to download Android artifact from cache server: %+v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("error %s while downloading Android artifact from %q", resp.Status, downloadURL.String())
	}
	out, err := os.CreateTemp(os.TempDir(), "cache-*")
	if err != nil {
		return "", fmt.Errorf("failed to create a temp file on host: %+v", err)
	}
	defer out.Close()
	if _, err = io.Copy(out, resp.Body); err != nil {
		return "", fmt.Errorf("failed to copy request data to tempfile: %+v", err)
	}
	return out.Name(), nil
}
