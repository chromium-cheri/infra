// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flex

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/beevik/etree"
	dac "github.com/xinsnake/go-http-digest-auth-client"

	"go.chromium.org/luci/common/errors"
)

// TODO(josephsussman): Check the namespace URI.
func findIntInResponse(response string, tagname string) (int, error) {
	doc := etree.NewDocument()
	err := doc.ReadFromString(response)
	if err != nil {
		return 0, errors.Reason("failed to parse response").Err()
	}
	elem := doc.FindElement(fmt.Sprintf("//%s", tagname))
	value, err := strconv.Atoi(elem.Text())
	if err != nil {
		return 0, errors.Reason("failed to convert to int").Err()
	}
	return value, nil
}

func findReturnValue(response string) (int, error) {
	return findIntInResponse(response, "ReturnValue")
}

func findPowerState(response string) (int, error) {
	return findIntInResponse(response, "PowerState")
}

type AMTClient struct {
	uri, username, password string
}

func NewAMTClient(hostname string, username string, password string) AMTClient {
	protocol := "http"
	port := 16992
	uri := fmt.Sprintf("%s://%s:%d/wsman", protocol, hostname, port)
	return AMTClient{uri, username, password}
}

func (c AMTClient) Post(request string) (string, error) {
	t := dac.NewTransport(c.username, c.password)
	r, err := http.NewRequest("POST", c.uri, strings.NewReader(request))
	if err != nil {
		return "", errors.Reason("failed to create the request").Err()
	}
	r.Header.Add("Content-Type", "application/soap+xml;charset=UTF-8")
	resp, err := t.RoundTrip(r)
	if err != nil {
		return "", errors.Reason("failed to post the data").Err()
	}
	// Work around the following linter error:
	// Error return value of `resp.Body.Close` is not checked (errcheck)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", errors.Reason("responded with status %d", resp.StatusCode).Err()
	}
	body, _ := io.ReadAll(resp.Body)
	return string(body), nil
}

// AMTPresent returns true if the client URI is accessible.
func (c AMTClient) AMTPresent() bool {
	client := http.Client{
		Timeout: 500 * time.Millisecond,
	}
	_, err := client.Get(c.uri)
	return err == nil
}

func (c AMTClient) GetPowerState() (int, error) {
	body, err := c.Post(GetPowerStateRequest(c.uri))
	if err != nil {
		return 0, err
	}
	state, err := findPowerState(body)
	if err != nil {
		return 0, err
	}
	return state, nil
}

func (c AMTClient) PowerOn() error {
	body, err := c.Post(SetPowerStateRequest(c.uri, PowerStates["on"]))
	if err != nil {
		return err
	}
	rvalue, err := findReturnValue(body)
	if err != nil {
		return err
	}
	if rvalue != 0 {
		return errors.Reason("power on failed with: %d", rvalue).Err()
	}
	return nil
}

func (c AMTClient) PowerOff() error {
	body, err := c.Post(SetPowerStateRequest(c.uri, PowerStates["off"]))
	if err != nil {
		return err
	}
	rvalue, err := findReturnValue(body)
	if err != nil {
		return err
	}
	if rvalue != 0 {
		return errors.Reason("power off failed with: %d", rvalue).Err()
	}
	return nil
}
