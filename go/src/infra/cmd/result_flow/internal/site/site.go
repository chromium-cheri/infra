// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package site contains site local constants for the Result Flow.
package site

import (
	"os"
	"path/filepath"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
)

// RunType represents the type for the result flow run.
type RunType int32

const (
	// UndefinedType is the default value of RunType.
	UndefinedType RunType = 0
	// CTPPreprocess is the type that executes before the test execution
	// in a CTP build. It processes the CTP build's metadata for end users.
	CTPPreprocess RunType = 1
	// CTPPostprocess runs after the test execution in a CTP build.
	// It updates the CTP build's final status.
	CTPPostprocess RunType = 2
	// TestRunner executes after each run of test runner. It processes
	// and uploads the test status and result to Bigquery.
	TestRunner RunType = 3
)

// Destination represents the format and table for the Result Flow's output.
type Destination int32

const (
	// TestPlanResult contains the metadata and status of a TestPlan run.
	TestPlanResult Destination = 0
	// TestRunResult represents the result and status of a Skylab test run.
	TestRunResult Destination = 1
	// TestCaseResult describes the result of an individual test case.
	TestCaseResult Destination = 2
)

// PubSubConfig contains the config to interact with Pub/Sub.
type PubSubConfig struct {
	Project      string
	Topic        string
	Subscription string
}

// BuildbucketConfig contains the config to interact with Buildbucket.
type BuildbucketConfig struct {
	Host    string
	Project string
	Bucket  string
	Builder string
}

// BigqueryConfig contains the config to interact with Bigquery.
type BigqueryConfig struct {
	Project string
	Dataset string
	Table   string
}

// Environment contains environment specific values.
type Environment struct {
	// Pubsub-specific settings
	MsgConf              map[RunType]PubSubConfig
	MaxReceivingMessages int

	// Auth setting.
	ServiceAccount string

	// Buildbucket-specific settings.
	BuildbucketConf map[RunType]BuildbucketConfig
	Fields          map[RunType][]string

	// Bigquery config.
	BigqueryConf map[Destination]BigqueryConfig
}

// DefaultAuthOptions is an auth.Options struct prefilled with chrome-infra
// defaults.
//
// TODO: This is copied from the Go swarming client.  We should probably get our
// own OAuth client credentials at some point.
var DefaultAuthOptions = auth.Options{
	// Note that ClientSecret is not really a secret since it's hardcoded into
	// the source code (and binaries). It's totally fine, as long as it's callback
	// URI is configured to be 'localhost'. If someone decides to reuse such
	// ClientSecret they have to run something on user's local machine anyway
	// to get the refresh_token.
	ClientID:     "446450136466-2hr92jrq8e6i4tnsa56b52vacp7t3936.apps.googleusercontent.com",
	ClientSecret: "uBfbay2KCy9t4QveJ-dOqHtp",
	SecretsDir:   SecretsDir(),
	Scopes:       []string{auth.OAuthScopeEmail},
}

// DefaultPRPCOptions is used for PRPC clients.  If it is nil, the
// default value is used.  See prpc.Options for details.
//
// This is provided so it can be overridden for testing.
var DefaultPRPCOptions *prpc.Options

// SecretsDir returns an absolute path to a directory (in $HOME) to keep secret
// files in (e.g. OAuth refresh tokens) or an empty string if $HOME can't be
// determined (happens in some degenerate cases, it just disables auth token
// cache).
func SecretsDir() string {
	configDir := os.Getenv("XDG_CACHE_HOME")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".cache")
	}
	return filepath.Join(configDir, "result_flow", "auth")
}
