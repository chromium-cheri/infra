// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flex

import (
	"fmt"
	"net/http"
	"strings"

	"go.chromium.org/luci/common/errors"
)

type Client struct {
	uri, username, password string
}

func NewClient(hostname string, username string, password string) Client {
	protocol := "http"
	port := 16992
	path := "/wsman"

	uri := fmt.Sprintf("%s://%s:%d%s", protocol, hostname, port, path)

	return Client{uri, username, password}
}

func (c Client) Post(request string) error {
	reader := strings.NewReader(request)
	resp, err := http.Post(c.uri, "application/soap+xml;charset=UTF-8", reader)
	if err != nil {
		return errors.Reason("failed to post the data").Err()
	}
	// Work around the following  linter error:
	// Error return value of `resp.Body.Close` is not checked (errcheck)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errors.Reason("responded with status %d", resp.StatusCode).Err()
	}
	return nil
}

func (c Client) PowerOn() error {
	err := c.Post(PowerStateRequest(c.uri, PowerStates["on"]))
	if err != nil {
		return errors.Reason("failed to power on").Err()
	}
	return nil
}

func (c Client) PowerOff() error {
	err := c.Post(PowerStateRequest(c.uri, PowerStates["off"]))
	if err != nil {
		return errors.Reason("failed to power off").Err()
	}
	return nil
}
