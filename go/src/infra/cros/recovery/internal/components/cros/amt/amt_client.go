// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package amt

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/beevik/etree"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
)

// Map of human-readable states to AMT power states.
var powerStateMap = map[string]int{
	"on":  2,
	"off": 8,
}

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

// AMTClient holds WS-Management connection data.
type AMTClient struct {
	uri, username, password string
	useTLS                  bool
	t                       *http.Transport
	nc                      int
}

// NewAMTClient returns a new AMTClient instance.
func NewAMTClient(ctx context.Context, hostname string, username string, password string, useTLS bool) *AMTClient {
	protocol, port := "http", 16992
	d := net.Dialer{DualStack: true}
	t := http.Transport{DialContext: d.DialContext}
	if useTLS {
		protocol, port = "https", 16993
		tlsConfig := tls.Config{InsecureSkipVerify: true}
		t = http.Transport{
			DialContext:     d.DialContext,
			TLSClientConfig: &tlsConfig,
		}
	}
	uri := fmt.Sprintf("%s://%s:%d/wsman", protocol, hostname, port)
	log.Infof(ctx, "Using AMT manager URI: %s", uri)
	return &AMTClient{uri, username, password, useTLS, &t, 0}
}

// post does an HTTP POST with the given request envelope and returns the
// response envelope. An error is always returned if there's a soap:Fault
// element in the response body or the HTTP status isn't 200.
func (c AMTClient) post(ctx context.Context, request string) (string, error) {
	log.Debugf(ctx, "Posting HTTP request: %s", request)
	status, wwwAuth, response, err := c.roundTrip(ctx, "", request)
	if err != nil {
		return "", err
	}
	// Respond to any HTTP digest challenge.
	if status == http.StatusUnauthorized {
		log.Debugf(ctx, "Parsing digest response: %s", wwwAuth)
		dr, err := parseDigestResponse(wwwAuth)
		if err != nil {
			return "", err
		}
		log.Debugf(ctx, "Got digestResponse: %q", dr)
		log.Debugf(ctx, "Parsing URL: %s", c.uri)
		uri, err := parseURI(c.uri)
		if err != nil {
			return "", err
		}
		c.nc++
		da, err := dr.newAuthorization(http.MethodPost, uri, c.username, c.password, request, c.nc)
		if err != nil {
			return "", err
		}
		log.Debugf(ctx, "Got digestAuthorization: %q", da)
		status, _, response, err = c.roundTrip(ctx, da.String(), request)
		if err != nil {
			return "", err
		}
	}
	log.Debugf(ctx, "Received HTTP status code: %d", status)
	if status != http.StatusOK {
		// Ensure that we return an error if the status isn't "200 OK".
		return "", errors.Reason("responded with HTTP status %q", http.StatusText(status)).Err()
	}
	log.Debugf(ctx, "Received HTTP response: %s", response)
	return response, nil
}

func parseURI(urlRaw string) (string, error) {
	u, err := url.ParseRequestURI(urlRaw)
	if err != nil {
		return "", err
	}
	return u.RequestURI(), nil
}

// roundTrip posts the given envelope XML and returns the HTTP status,
// WWW-Authenticate header, and body of the response.
func (c AMTClient) roundTrip(ctx context.Context, authHdr, body string) (int, string, string, error) {
	req, err := http.NewRequest(http.MethodPost, c.uri, strings.NewReader(body))
	if err != nil {
		return 0, "", "", err
	}
	req.WithContext(ctx)
	req.Header.Add("content-type", "application/soap+xml; charset=utf-8")
	if authHdr != "" {
		req.Header.Add("Authorization", authHdr)
	}

	resp, err := c.t.RoundTrip(req)
	if err != nil {
		return 0, "", "", err
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", "", err
	}

	return resp.StatusCode, resp.Header.Get("WWW-Authenticate"), string(respBody), nil
}

// GetPowerState returns the power state as an int.
func (c AMTClient) GetPowerState(ctx context.Context) (int, error) {
	resp, err := c.post(ctx, createReadAMTPowerStateRequest(c.uri))
	if err != nil {
		return 0, err
	}
	state, err := findPowerState(resp)
	if err != nil {
		return 0, err
	}
	log.Debugf(ctx, "Got power state: %d", state)
	return state, nil
}

// SetPowerState attempts to set the specified power state: possible values are "on" or "off".
func (c AMTClient) SetPowerState(ctx context.Context, state string) error {
	if newState, exists := powerStateMap[state]; exists {
		currentState, err := c.GetPowerState(ctx)
		if err != nil {
			return err
		}
		if newState == currentState {
			log.Debugf(ctx, "AMT power state is already: %s", state)
			return nil
		}
		resp, err := c.post(ctx, createUpdateAMTPowerStateRequest(c.uri, newState))
		if err != nil {
			return err
		}
		rvalue, err := findReturnValue(resp)
		if err != nil {
			return err
		}
		if rvalue != 0 {
			return errors.Reason("set power state failed with: %d", rvalue).Err()
		}
		return nil
	} else {
		return errors.Reason("power state is missing from powerStateMap").Err()
	}
}
