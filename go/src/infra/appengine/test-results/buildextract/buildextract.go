// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildextract implements a HTTP client for the Chrome
// build extracts API.
//
// Example:
//
//   c := buildextract.NewClient(http.DefaultClient)
//   data, err := c.GetMasterJSON("chromium.mac")
//   // Error check elided.
//   io.Copy(os.Stdout, data)
//   data.Close()
//
package buildextract

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"

	"github.com/luci/luci-go/grpc/prpc"
	milo "github.com/luci/luci-go/milo/api/proto"
)

// BaseURL is the base URL of the Milo API.
const BaseURL = "https://luci-milo.appspot.com"

// StatusError is returned when the HTTP roundtrip succeeds,
// but the response's status code is not http.StatusOK.
type StatusError struct {
	StatusCode int
	Status     string
	Body       []byte
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("buildextract: response status code: %d", e.StatusCode)
}

// Interface is the methods that a buildextract client should provide.
//
// See Client for an implementation of this interface that
// communicates with the live service.
// See TestingClient for a client that can be used in external package tests.
type Interface interface {
	GetMasterJSON(master string) (io.ReadCloser, error)
	GetBuildsJSON(builder, master string, numBuilds int) (io.ReadCloser, error)
}

var _ Interface = (*Client)(nil)

// Client is the PRPC client and configuration used to make requests.
// Safe for concurrent use.
type Client struct {
	*prpc.Client
}

// NewClient returns a Client initialized with the supplied
// http.Client. The returned client is ready to make requests to the API.
func NewClient(c *http.Client) *Client {
	return &Client{
		C:    c,
		Host: Host,
	}
}

// GetMasterJSON returns the masters data as JSON for the supplied arguments.
//
// If the returned error is non-nil, the caller is responsible for
// closing the retured io.ReadCloser.
func (c *Client) GetMasterJSON(master string) (io.ReadCloser, error) {
	ctx := context.Background()
	req := &milo.MasterRequest{Name: master}
	rsp := &milo.CompressedMasterJSON{}
	err := c.Call(ctx, "milo.Buildbot", "GetCompressedMasterJSON", req, rsp)
	if err != nil {
		return nil, err
	}
}

// GetBuildsJSON returns the builds data as JSON for the supplied
// arguments.
//
// If the returned error is non-nil, the caller is responsible for
// closing the retured io.ReadCloser.
func (c *Client) GetBuildsJSON(builder, master string, numBuilds int) (io.ReadCloser, error) {
	u, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, err
	}
	u.Path = path.Join(u.Path, "/get_builds")

	val := url.Values{}
	val.Set("builder", builder)
	val.Set("master", master)
	val.Set("num_builds", strconv.Itoa(numBuilds))
	u.RawQuery = val.Encode()

	return c.doRequest(&http.Request{
		Method: "GET",
		URL:    u,
	})
}
