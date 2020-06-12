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
	"context"
	"net/http"

	"github.com/golang/protobuf/proto"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/config"
	"go.chromium.org/luci/config/server/cfgclient"
	"go.chromium.org/luci/config/server/cfgclient/textproto"
	"go.chromium.org/luci/config/validation"
	"go.chromium.org/luci/server/router"

	"infra/appengine/arquebus/app/util"
)

const (
	configFile = "config.cfg"
)

// unique type to prevent assignment.
type ctxKeyTypeConfig struct{}
type ctxKeyTypeConfigMeta struct{}

// unique key used to store and retrieve context.
var ctxKeyConfig = ctxKeyTypeConfig{}
var ctxKeyConfigMeta = ctxKeyTypeConfigMeta{}

// storedConfig holds a binary serialized copy of Config proto.
type storedConfig struct {
	_kind  string                `gae:"$kind,StoredConfig"`
	_extra datastore.PropertyMap `gae:"-,extra"`

	ID       string `gae:"$id"`
	Config   []byte `gae:",noindex"`
	Revision string `gae:",noindex"`
}

// Update fetches the config and puts it into the datastore.
//
// It is then used by all requests that go through Middleware.
func Update(c context.Context) error {
	var cfg Config
	var meta config.Meta
	err := cfgclient.Get(
		c,
		cfgclient.AsService,
		cfgclient.CurrentServiceConfigSet(c),
		configFile,
		textproto.Message(&cfg),
		&meta,
	)
	if err != nil {
		return errors.Annotate(err, "failed to fetch the config").Err()
	}

	blob, err := proto.Marshal(&cfg)
	if err != nil {
		return errors.Annotate(err, "failed to marshal the config").Err()
	}

	err = datastore.RunInTransaction(c, func(c context.Context) error {
		cur := storedConfig{ID: configFile}
		if err := datastore.Get(c, &cur); err != nil && err != datastore.ErrNoSuchEntity {
			return err
		}
		if cur.Revision == meta.Revision {
			logging.Infof(c, "Config is up-to-date at rev %q", cur.Revision)
			return nil
		}
		logging.Infof(c, "Updating config %q -> %q", cur.Revision, meta.Revision)
		return datastore.Put(c, &storedConfig{
			ID:       configFile,
			Config:   blob,
			Revision: meta.Revision,
		})
	}, nil)
	if err != nil {
		return errors.Annotate(err, "datastore error when saving the config").Err()
	}
	return nil
}

// fetch fetches the config stored in the datastore.
func fetch(c context.Context) (cfg *Config, rev string, err error) {
	ent := storedConfig{ID: configFile}
	if err := datastore.Get(c, &ent); err != nil {
		return nil, "", errors.Annotate(err, "failed to fetch the config").Err()
	}
	cfg = &Config{}
	if err := proto.Unmarshal(ent.Config, cfg); err != nil {
		return nil, "", errors.Annotate(err, "failed to unmarshal the stored config").Err()
	}
	return cfg, ent.Revision, nil
}

// Get returns the config stored in the context.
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

	c.Context = SetConfig(c.Context, &cfg)
	c.Context = SetConfigMeta(c.Context, &meta)
	next(c)
}

// SetConfig installs cfg into c.
func SetConfig(c context.Context, cfg *Config) context.Context {
	return context.WithValue(c, ctxKeyConfig, cfg)
}

// SetConfigMeta installs the Config.Meta into c.
func SetConfigMeta(c context.Context, meta *config.Meta) context.Context {
	return context.WithValue(c, ctxKeyConfigMeta, meta)
}

// GetConfigRevision returns the revision of the current config.
func GetConfigRevision(c context.Context) string {
	meta := c.Value(ctxKeyConfigMeta).(*config.Meta)
	return meta.Revision
}

// SetupValidation adds validation rules for configuration data pushed via
// luci-config.
func SetupValidation(rules *validation.RuleSet) {
	rules.Add("services/${appid}", configFile, validateConfig)
}

// IsEqual returns whether the IssueQuery objects are equal.
func (lhs *IssueQuery) IsEqual(rhs *IssueQuery) bool {
	// IssueQuery is a proto-generated struct.
	return (lhs.Q == rhs.Q &&
		util.EqualSortedLists(lhs.ProjectNames, rhs.ProjectNames))
}
