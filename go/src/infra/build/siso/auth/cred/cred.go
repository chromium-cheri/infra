// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cred provides gRPC / API credentials to authenticate to network services.
package cred

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/gcloud/googleoauth"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// Cred holds credentials and derived values.
type Cred struct {
	authenticator  *auth.Authenticator
	rpcCredentials credentials.PerRPCCredentials
	tokenSource    oauth2.TokenSource
}

// AuthOpts returns the LUCI auth options that Siso uses.
func AuthOpts() auth.Options {
	authOpts := chromeinfra.DefaultAuthOptions()
	authOpts.Scopes = []string{
		auth.OAuthScopeEmail,
		"https://www.googleapis.com/auth/cloud-platform",
	}
	return authOpts
}

// New creates a Cred using LUCI auth's default options.
// It ensures that the user is logged in and returns an error otherwise.
func New(ctx context.Context, interactive bool) (Cred, error) {
	loginMode := auth.SilentLogin
	if interactive {
		loginMode = auth.InteractiveLogin
	}

	authenticator := auth.NewAuthenticator(ctx, loginMode, AuthOpts())
	if err := authenticator.CheckLoginRequired(); err != nil {
		// If we're in an interactive session, ask the user to login.
		if errors.Is(err, auth.ErrLoginRequired) {
			if err := authenticator.Login(); err != nil {
				return Cred{}, fmt.Errorf("failed to login: %w", err)
			}
		} else {
			return Cred{}, err
		}
	}

	tokenSource, err := authenticator.TokenSource()
	if err != nil {
		return Cred{}, err
	}

	rpcCredentials, err := authenticator.PerRPCCredentials()
	if err != nil {
		return Cred{}, err
	}

	return Cred{
		authenticator:  authenticator,
		rpcCredentials: rpcCredentials,
		tokenSource:    tokenSource,
	}, nil
}

// GRPCDialOptions returns grpc's dial options to use the credential.
func (c Cred) GRPCDialOptions() []grpc.DialOption {
	if c.rpcCredentials == nil {
		return nil
	}
	return []grpc.DialOption{
		grpc.WithPerRPCCredentials(c.rpcCredentials),
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{})),
	}
}

// ClientOptions returns googleapi's client options to use the credential.
func (c Cred) ClientOptions() []option.ClientOption {
	if c.tokenSource == nil {
		return nil
	}
	return []option.ClientOption{
		option.WithTokenSource(c.tokenSource),
	}
}

// CheckToken prints various details about the current credentials.
// TODO(philwo): Refactor luci-auth to expose this functionality instead of reimplementing it here.
func (c Cred) CheckToken(ctx context.Context) error {
	// Grab the active token.
	tok, err := c.authenticator.GetAccessToken(time.Minute)
	if err != nil {
		return fmt.Errorf("can't grab an access token: %w", err)
	}

	// When using access tokens, ask the Google endpoint for details of the
	// token.
	info, err := googleoauth.GetTokenInfo(ctx, googleoauth.TokenInfoParams{
		AccessToken: tok.AccessToken,
	})
	if err != nil {
		return fmt.Errorf("failed to call token info endpoint: %w", err)
	}
	if info.Email != "" {
		fmt.Printf("Logged in as %s.\n\n", info.Email)
	} else if info.Sub != "" {
		fmt.Printf("Logged in as uid %q.\n\n", info.Sub)
	}
	fmt.Printf("OAuth token details:\n")
	fmt.Printf("  Client ID: %s\n", info.Aud)
	fmt.Printf("  Scopes:\n")
	for _, scope := range strings.Split(info.Scope, " ") {
		fmt.Printf("    %s\n", scope)
	}

	return nil
}
