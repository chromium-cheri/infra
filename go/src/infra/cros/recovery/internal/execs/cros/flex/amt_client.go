// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package flex

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/beevik/etree"
	dac "github.com/xinsnake/go-http-digest-auth-client"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
)

const (
	schemaBaseURI    = "http://schemas.dmtf.org/wbem/wscim/1/cim-schema/2/"
	getPowerStateURI = schemaBaseURI + "CIM_AssociatedPowerManagementService"
	setPowerStateURI = schemaBaseURI + "CIM_PowerManagementService"
)

func parseResponse(response string) (*etree.Document, error) {
	doc := etree.NewDocument()
	err := doc.ReadFromString(response)
	if err != nil {
		return nil, errors.Reason("failed to parse the response").Err()
	}
	return doc, nil
}

// Find the power state in the CIM_AssociatedPowerManagementService response.
func findPowerState(response string) (int, error) {
	doc, _ := parseResponse(response)
	pselem := doc.SelectElement(
		fmt.Sprintf(".//[namespace-uri()=%s]PowerState", getPowerStateURI))
	psint, err := strconv.Atoi(pselem.Text())
	if err != nil {
		return 0, errors.Reason("failed to convert PowerState to int").Err()
	}
	return psint, nil
}

// Find the return value in the CIM_PowerManagementService response.
func findReturnValue(response string) (int, error) {
	doc, _ := parseResponse(response)
	rvelem := doc.SelectElement(
		fmt.Sprintf(".//[namespace-uri()=%s]ReturnValue", setPowerStateURI))
	rvint, err := strconv.Atoi(rvelem.Text())
	if err != nil {
		return 0, errors.Reason("failed to convert ReturnValue to int").Err()
	}
	return rvint, nil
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

func (c AMTClient) Post(ctx context.Context, request string) (string, error) {
	log.Infof(ctx, "Posting request to %s: %s", c.uri, request)
	t := dac.NewTransport(c.username, c.password)
	r, _ := http.NewRequest("POST", c.uri, strings.NewReader(request))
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
	log.Infof(ctx, "Response received: %s", string(body))
	return string(body), nil
}

func (c AMTClient) PowerState(ctx context.Context) (int, error) {
	body, err := c.Post(ctx, GetPowerStateRequest(c.uri))
	if err != nil {
		return 0, err
	}
	pstate, err := findPowerState(body)
	if err != nil {
		return 0, err
	}
	return pstate, nil
}

func (c AMTClient) PowerOn(ctx context.Context) error {
	body, err := c.Post(ctx, SetPowerStateRequest(c.uri, PowerStates["on"]))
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

func (c AMTClient) PowerOff(ctx context.Context) error {
	body, err := c.Post(ctx, SetPowerStateRequest(c.uri, PowerStates["off"]))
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

func (c AMTClient) PowerCycle(ctx context.Context) error {
	body, err := c.Post(ctx, SetPowerStateRequest(c.uri, PowerStates["reboot"]))
	if err != nil {
		return err
	}
	rvalue, err := findReturnValue(body)
	if err != nil {
		return err
	}
	if rvalue != 0 {
		return errors.Reason("reboot failed with: %d", rvalue).Err()
	}
	return nil
}
