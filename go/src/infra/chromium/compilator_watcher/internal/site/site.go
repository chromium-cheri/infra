// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package site contains site local constants for the compilator watcher.
package site

import (
  "flag"
  "fmt"
  "os"
  "path/filepath"

  "github.com/google/uuid"
  "go.chromium.org/luci/auth"
  buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
  "go.chromium.org/luci/common/api/gitiles"
  "go.chromium.org/luci/grpc/prpc"
)

// Environment contains environment specific values.
type Environment struct {
  LUCIProject     string
  SwarmingService string
  LogDogHost      string
  ServiceAccount  string
}

// BuildbucketBuilderInfo contains information for initializing a
// Buildbucket client that talks to a specific builder.
type BuildbucketBuilderInfo struct {
  Host      string
  BuilderID *buildbucket_pb.BuilderID
}

// Wrapped returns the environment wrapped in a helper type to satisfy
// the worker.Environment interface and swarming.Environment interface.
func (e Environment) Wrapped() EnvWrapper {
  return EnvWrapper{e: e}
}

// EnvWrapper wraps Environment to satisfy the worker.Environment
// interface and swarming.Environment interface.
type EnvWrapper struct {
  e Environment
}

// LUCIProject implements worker.Environment.
func (e EnvWrapper) LUCIProject() string {
  return e.e.LUCIProject
}

// LogDogHost implements worker.Environment.
func (e EnvWrapper) LogDogHost() string {
  return e.e.LogDogHost
}

// GenerateLogPrefix implements worker.Environment.
func (e EnvWrapper) GenerateLogPrefix() string {
  return "compilator_watcher/" + uuid.New().String()
}

// EnvFlags controls selection of the environment: either prod (default) or dev.
type EnvFlags struct {
  dev bool
}

// Register sets up the -dev argument.
func (f *EnvFlags) Register(fl *flag.FlagSet) {
  fl.BoolVar(&f.dev, "dev", false, "Run in dev environment.")
}

// Env returns the environment, either dev or prod.
func (f EnvFlags) Env() Environment {
  return Environment{
    LUCIProject:     "chromium",
    SwarmingService: "https://chromium-swarm.appspot.com/",
    LogDogHost:      "luci-logdog.appspot.com",
    ServiceAccount:  "chromium-orchestrator@chops-service-accounts.iam.gserviceaccount.com",
  }

}

// DefaultAuthOptions is an auth.Options struct prefilled with chrome-infra
// defaults.
var DefaultAuthOptions = auth.Options{
  // Note that ClientSecret is not really a secret since it's hardcoded into
  // the source code (and binaries). It's totally fine, as long as it's callback
  // URI is configured to be 'localhost'. If someone decides to reuse such
  // ClientSecret they have to run something on user's local machine anyway
  // to get the refresh_token.
  ClientID:     "446450136466-2hr92jrq8e6i4tnsa56b52vacp7t3936.apps.googleusercontent.com",
  ClientSecret: "uBfbay2KCy9t4QveJ-dOqHtp",
  SecretsDir:   SecretsDir(),
  Scopes:       []string{auth.OAuthScopeEmail, gitiles.OAuthScope},
}

// VersionNumber is the version number for the tool. It follows the Semantic
// Versioning Specification (http://semver.org) and the format is:
// "MAJOR.MINOR.0+BUILD_TIME".
// We can ignore the PATCH part (i.e. it's always 0) to make the maintenance
// work easier.
// We can also print out the build time (e.g. 20060102150405) as the METADATA
// when show version to users.
const VersionNumber = "2.1.2"

// DefaultPRPCOptions is used for PRPC clients.  If it is nil, the
// default value is used.  See prpc.Options for details.
//
// This is provided so it can be overridden for testing.
var DefaultPRPCOptions = prpcOptionWithUserAgent(fmt.Sprintf("compilator_watcher/%s", VersionNumber))

// UFSPRPCOptions is used for UFS PRPC clients.
var UFSPRPCOptions = prpcOptionWithUserAgent("compilator_watcher/6.0.0")

// SecretsDir returns an absolute path to a directory (in $HOME) to keep secret
// files in (e.g. OAuth refresh tokens) or an empty string if $HOME can't be
// determined (happens in some degenerate cases, it just disables auth token
// cache).
func SecretsDir() string {
  configDir := os.Getenv("XDG_CACHE_HOME")
  if configDir == "" {
    configDir = filepath.Join(os.Getenv("HOME"), ".cache")
  }
  return filepath.Join(configDir, "compilator_watcher", "auth")
}

// prpcOptionWithUserAgent create prpc option with custom UserAgent.
//
// DefaultOptions provides Retry ability in case we have issue with service.
func prpcOptionWithUserAgent(userAgent string) *prpc.Options {
  options := *prpc.DefaultOptions()
  options.UserAgent = userAgent
  return &options
}
