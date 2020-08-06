// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"net/http"

	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"
	"golang.org/x/net/context"
	"google.golang.org/api/idtoken"
)

// TODO: do jwt's from other environments (GCE instance behind a load balancer, e.g.) put these elsewhere?
func validateJWTFromAppEngine(ctx context.Context, iapJWT, projectNumber, projectID string) (*idtoken.Payload, error) {
	aud := fmt.Sprintf("/projects/%s/apps/%s", projectNumber, projectID)
	payload, err := idtoken.Validate(ctx, iapJWT, aud)
	if err != nil {
		logging.Errorf(ctx, "couldn't validate jwt payload for aud: %q", aud)
		return nil, fmt.Errorf("idtoken.Validate: %v", err)
	}
	return payload, nil
}

var (
	ErrMissingJWTAssertionHeader = errors.New("No X-Goog-Iap-Jwt-Assertion header present")
)

const (
	IAPJWTAssertionHeader = "X-Goog-Iap-Jwt-Assertion"
)

/**
* IAPAuthMethod implements auth.Method for use with GCP's Identity Aware Proxy.
 */
type IAPAuthMethod struct {
	// NumericProjectID is a string-formatted integer ID that identifies the GCP project.
	NumericProjectID string
	// AppID is the appengine project id.
	AppID string
}

// Authenticate returns a User if authentication is successful, otherwise it returns
// an error.
func (a *IAPAuthMethod) Authenticate(ctx context.Context, r *http.Request) (*auth.User, error) {
	logging.Infof(ctx, "iap auth settings: %+v", *a)
	iapJwt, ok := r.Header[IAPJWTAssertionHeader]
	if !ok {
		logging.Debugf(ctx, "No IAP JWT assertion present in request.")
		return nil, ErrMissingJWTAssertionHeader
	}

	jwtPayload, err := validateJWTFromAppEngine(ctx, iapJwt[0], a.NumericProjectID, a.AppID)
	if err != nil {
		logging.Errorf(ctx, "validating iap jwt header: %v", err)
		return nil, err
	}

	email, ok := jwtPayload.Claims["email"]
	if !ok {
		return nil, fmt.Errorf("No email claim")
	}

	// TODO: OAuth scopes?
	emailStr := email.(string)
	ret := &auth.User{
		Identity: identity.Identity("user:" + emailStr),
		Email:    emailStr,
	}
	logging.Debugf(ctx, "auth.User: %+v", ret)
	return ret, nil
}
