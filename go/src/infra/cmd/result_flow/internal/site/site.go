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

// PubSubConfig contains the config to interact with Pub/Sub.
type PubSubConfig struct {
	Project              string
	Topic                string
	Subscription         string
	MaxReceivingMessages int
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

// Source is a wrapper for the source side configuration.
type Source struct {
	PubSub PubSubConfig
	BB     BuildbucketConfig
	Fields []string
}

// Target is a wrapper for the target side configuration.
type Target struct {
	BQ BigqueryConfig
}

// Environment contains environment specific values.
// TODO(linxinan): move the environment config to infra/config repo before
// result flow is ready to run in Recipe.
type Environment struct {
	// Pubsub-specific settings

	// Source of the flow.
	CTP    Source
	Skylab Source

	// Destination of th flow.
	TestPlanResult Target
	TestRunResult  Target
	TestCaseResult Target
}

var (
	defaultProject    = "chromeos-test-platform-data"
	defaultDataset    = "analytics"
	defaultMaxMessage = 50
	ctpBuildbucket    = BuildbucketConfig{
		"cr-buildbucket.appspot.com",
		"chromeos",
		"testplatform",
		"cros_test_platform",
	}

	skylabBuildbucket = BuildbucketConfig{
		"cr-buildbucket.appspot.com",
		"chromeos",
		"testplatform",
		"test_runner",
	}

	ctpPubsub = PubSubConfig{
		defaultProject,
		"result_flow_topic_ctp",
		"result_flow_sub_ctp",
		defaultMaxMessage,
	}

	skylabPubsub = PubSubConfig{
		defaultProject,
		"result_flow_topic_skylab",
		"result_flow_sub_skylab",
		defaultMaxMessage,
	}

	ctpFields = []string{
		"id",
		"status",
		"input.properties",
		"output.properties",
		"create_time",
		"start_time",
		"end_time",
	}

	skylabFields = []string{
		"id",
		"status",
		"output.properties",
		"create_time",
		"start_time",
		"end_time",
	}

	testPlanResultBigquery = BigqueryConfig{
		defaultProject,
		defaultDataset,
		"TestPlanResult",
	}

	testRunResultBigquery = BigqueryConfig{
		defaultProject,
		defaultDataset,
		"TestRunResult",
	}

	testCaseResultBigquery = BigqueryConfig{
		defaultProject,
		defaultDataset,
		"TestCaseResult",
	}
)

// Prod is the environment for prod.
var Prod = Environment{
	CTP: Source{
		PubSub: ctpPubsub,
		BB:     ctpBuildbucket,
		Fields: ctpFields,
	},

	Skylab: Source{
		PubSub: skylabPubsub,
		BB:     skylabBuildbucket,
		Fields: skylabFields,
	},

	TestPlanResult: Target{testPlanResultBigquery},
	TestRunResult:  Target{testRunResultBigquery},
	TestCaseResult: Target{testCaseResultBigquery},
}

var (
	// Dev handles the prod CTP/test runner build, but insert
	// their results to dev tables.
	ctpPubsubDev = PubSubConfig{
		defaultProject,
		"result_flow_topic_ctp-dev",
		"result_flow_sub_ctp-dev",
		defaultMaxMessage,
	}

	skylabPubsubDev = PubSubConfig{
		defaultProject,
		"result_flow_topic_skylab-dev",
		"result_flow_sub_skylab-dev",
		defaultMaxMessage,
	}

	defaultDatasetDev = "analytics-dev"

	testPlanResultBigqueryDev = BigqueryConfig{
		defaultProject,
		defaultDatasetDev,
		"TestPlanResult",
	}

	testRunResultBigqueryDev = BigqueryConfig{
		defaultProject,
		defaultDatasetDev,
		"TestRunResult",
	}

	testCaseResultBigqueryDev = BigqueryConfig{
		defaultProject,
		defaultDatasetDev,
		"TestCaseResult",
	}
)

// Dev is the environment for dev.
var Dev = Environment{
	CTP: Source{
		PubSub: ctpPubsubDev,
		BB:     ctpBuildbucket,
		Fields: ctpFields,
	},

	Skylab: Source{
		PubSub: skylabPubsubDev,
		BB:     skylabBuildbucket,
		Fields: skylabFields,
	},

	TestPlanResult: Target{testPlanResultBigqueryDev},
	TestRunResult:  Target{testRunResultBigqueryDev},
	TestCaseResult: Target{testCaseResultBigqueryDev},
}

const (
	authScopeBigquery = "https://www.googleapis.com/auth/bigquery.insertdata"
	authScopePubsub   = "https://www.googleapis.com/auth/pubsub"
)

// DefaultAuthOptions is an auth.Options struct prefilled with chrome-infra
// defaults. The credentials here are used for local test.
var DefaultAuthOptions = auth.Options{
	// Note that ClientSecret is not really a secret since it's hardcoded into
	// the source code (and binaries). It's totally fine, as long as it's callback
	// URI is configured to be 'localhost'. If someone decides to reuse such
	// ClientSecret they have to run something on user's local machine anyway
	// to get the refresh_token.
	ClientID:     "446450136466-2hr92jrq8e6i4tnsa56b52vacp7t3936.apps.googleusercontent.com",
	ClientSecret: "uBfbay2KCy9t4QveJ-dOqHtp",
	SecretsDir:   SecretsDir(),
	Scopes:       []string{auth.OAuthScopeEmail, authScopeBigquery, authScopePubsub},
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
