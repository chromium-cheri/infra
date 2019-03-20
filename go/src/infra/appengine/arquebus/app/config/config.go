// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package config implements interface for app-level configs for Arquebus.
package config

import (
	"net/http"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/config"
	"go.chromium.org/luci/config/server/cfgclient"
	"go.chromium.org/luci/config/server/cfgclient/textproto"
	"go.chromium.org/luci/config/validation"
	"go.chromium.org/luci/server/router"
	"golang.org/x/net/context"

	"infra/appengine/arquebus/app/util"
)

const configFile = "config.cfg"

// unique type to prevent assignment.
type ctxKeyTypeConfig struct{}
type ctxKeyTypeConfigMeta struct{}

// unique key used to store and retrieve context.
var ctxKeyConfig = ctxKeyTypeConfig{}
var ctxKeyConfigMeta = ctxKeyTypeConfigMeta{}

// Get returns the config pointed in a given context.
func Get(c context.Context) *Config {
	return c.Value(ctxKeyConfig).(*Config)
}

// Middleware loads the service config and installs it into the context.
func Middleware(c *router.Context, next router.Handler) {
	var cfg Config
	var meta config.Meta
	err := cfgclient.Get(
		c.Context,
		cfgclient.AsService,
		cfgclient.CurrentServiceConfigSet(c.Context),
		configFile,
		textproto.Message(&cfg),
		&meta,
	)
	if err != nil {
		logging.WithError(err).Errorf(c.Context, "could not load application config")
		http.Error(c.Writer, "Internal server error", http.StatusInternalServerError)
		return
	}

	c.Context = setConfig(c.Context, &cfg)
	c.Context = setConfigMeta(c.Context, &meta)
	next(c)
}

// setConfig installs cfg into c.
func setConfig(c context.Context, cfg *Config) context.Context {
	return context.WithValue(c, ctxKeyConfig, cfg)
}

// setConfigMeta installs a given Config.Meta into c.
func setConfigMeta(c context.Context, meta *config.Meta) context.Context {
	return context.WithValue(c, ctxKeyConfigMeta, meta)
}

// GetConfigRevision returns the revision of the current config.
func GetConfigRevision(c context.Context) string {
	meta := c.Value(ctxKeyConfigMeta).(*config.Meta)
	return meta.Revision
}

// SetupValidation adds validation rules for configuration data pushed via
// luci-config.
func SetupValidation() {
	rules := &validation.Rules
	rules.Add("services/${appid}", configFile, validateConfig)
}

func validateConfig(c *validation.Context, configSet, path string, content []byte) error {
	cfg := &Config{}
	if err := proto.UnmarshalText(string(content), cfg); err != nil {
		c.Errorf("not a valid Config proto message: %s", err)
		return nil
	}
	// check duplicate IDs.
	dups := make([]string, 0, len(cfg.Assigners))
	seen := make(map[string]int)
	for _, ac := range cfg.Assigners {
		aid := ac.AssignerId
		if _, ok := seen[aid]; ok {
			dups = append(dups, aid)
		} else {
			seen[aid] = 0
		}
	}

	if len(dups) > 0 {
		c.Errorf("found duplicate assigner IDs: %s", dups)
		return nil
	}
	return nil
}

// IsEqual returns whether given IssueQuery objects are equal.
func (lhs *IssueQuery) IsEqual(rhs *IssueQuery) bool {
	return (lhs.Q == rhs.Q &&
		util.EqualSortedLists(lhs.ProjectNames, rhs.ProjectNames))
}
