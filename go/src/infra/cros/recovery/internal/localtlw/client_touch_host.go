// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package localtlw provides local implementation of TLW Access.
package localtlw

import (
	"context"
	"fmt"
	"time"

	xmlrpclib "go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/localtlw/xmlrpc"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	defaultTouchhostdPort = 9992
)

// CallTouchHostd executes a command on touchhostd.
func (c *tlwClient) CallTouchHostd(ctx context.Context, req *tlw.CallTouchHostdRequest) *tlw.CallTouchHostdResponse {
	// Translator to convert error to response structure.
	fail := func(err error) *tlw.CallTouchHostdResponse {
		return &tlw.CallTouchHostdResponse{
			Value: &xmlrpclib.Value{
				ScalarOneof: &xmlrpclib.Value_String_{
					String_: fmt.Sprintf("failed to call touchhostd with hostname%q: %s", req.GetResource(), err),
				},
			},
			Fault: true,
		}
	}
	// Check if the name was detected by loaded device.
	_, err := c.getDevice(ctx, req.GetResource())
	if err != nil {
		return fail(err)
	}

	val, err := callTouchHostd(ctx, req)
	if err != nil {
		return fail(err)
	}
	return val

}

// callTouchHostd implements the generic XMLRPC call to any API of touchhostd.
func callTouchHostd(ctx context.Context, req *tlw.CallTouchHostdRequest) (*tlw.CallTouchHostdResponse, error) {
	log.Debugf(ctx, "calling hostname %v...", req.GetResource())
	if req.GetMethod() == "" {
		return nil, errors.Reason("missing API method").Err()
	}
	if req.GetResource() == "" {
		return nil, errors.Reason("missing API resource (hostname)").Err()
	}
	callTimeout := 30 * time.Second
	if req.GetTimeout().GetSeconds() > 0 {
		callTimeout = req.GetTimeout().AsDuration()
	}
	client := xmlrpc.New(req.GetResource(), int(defaultTouchhostdPort))
	val, err := callXMLRpc(ctx, client, callTimeout, req.Method, req.GetArgs())
	if err != nil {
		return nil, errors.Annotate(err, "failed to call touchhostd XMLRPC").Err()
	}
	return &tlw.CallTouchHostdResponse{
		Value: val,
		Fault: false,
	}, nil
}

// callXMLRpc calls xmlrpc service with provided method and arguments.
func callXMLRpc(ctx context.Context, client *xmlrpc.XMLRpc, timeout time.Duration, method string, args []*xmlrpclib.Value) (*xmlrpclib.Value, error) {
	var iArgs []interface{}
	for _, ra := range args {
		iArgs = append(iArgs, ra)
	}
	log.Debugf(ctx, "calling touchhostd XMLRPC api with timeout %s", timeout)
	call := xmlrpc.NewCallTimeout(timeout, method, iArgs...)
	val := &xmlrpclib.Value{}
	if err := client.Run(ctx, call, val); err != nil {
		return nil, errors.Annotate(err, "unable to call touchhostd %q: %s", client, method).Err()
	}
	return val, nil
}
