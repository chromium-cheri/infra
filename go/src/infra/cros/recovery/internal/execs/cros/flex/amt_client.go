// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flex

import (
	"fmt"
	"net/http"
	"strings"

	dac "github.com/xinsnake/go-http-digest-auth-client"

	"go.chromium.org/luci/common/errors"
)

type Client struct {
	uri, username, password string
}

func NewClient(hostname string, username string, password string) Client {
	protocol := "http"
	port := 16992
	uri := fmt.Sprintf("%s://%s:%d/wsman", protocol, hostname, port)
	return Client{uri, username, password}
}

func (c Client) Post(request string) error {
	t := dac.NewTransport(c.username, c.password)
	r, _ := http.NewRequest("POST", c.uri, strings.NewReader(request))
	r.Header.Add("Content-Type", "application/soap+xml;charset=UTF-8")
	resp, err := t.RoundTrip(r)
	//resp, err := http.Post(c.uri, "application/soap+xml;charset=UTF-8", reader)
	if err != nil {
		return errors.Reason("failed to post the data").Err()
	}
	// Work around the following linter error:
	// Error return value of `resp.Body.Close` is not checked (errcheck)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errors.Reason("responded with status %d", resp.StatusCode).Err()
	}
	return nil
}

//func (c Client) PowerStatus() error {
//	request := GetRequest(c.uri, "CIM_AssociatedPowerManagementService")
//}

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

func (c Client) PowerCycle() error {
	err := c.Post(PowerStateRequest(c.uri, PowerStates["reboot"]))
	if err != nil {
		return errors.Reason("failed to reboot").Err()
	}
	return nil
}
