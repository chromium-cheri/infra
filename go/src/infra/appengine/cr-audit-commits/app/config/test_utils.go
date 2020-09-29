// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/config"
	"go.chromium.org/luci/config/cfgclient"
	cfgmem "go.chromium.org/luci/config/impl/memory"
	"go.chromium.org/luci/server/caching"

	cpb "infra/appengine/cr-audit-commits/app/proto"
	"infra/appengine/cr-audit-commits/app/rules"
)

var (
	sampleValidRefConfig = `
		gerrit_host: "new.googlesource.com"
		gerrit_repo: "new"
		ref: "master"
		starting_commit: "000000"
		monorail_project: "fakeproject"
		notifier_email: "notifier@cr-audit-commits-test.appspotmail.com"
		rules: {
			key: "manual-changes"
			value: {
				account: "*"
				rules: {acknowledgeMerge: {}}
				rules: {autoCommitsPerDay: {}}
				rules: {autoRevertsPerDay: {}}
				rules: {
					changeReviewed: {
						robots: "robot0@example.com"
						robots: "robot1@example.com"
					}
				}
				rules: {culpritAge: {}}
				rules: {culpritInBuild: {}}
				rules: {failedBuildIsAppropriateFailure: {}}
				rules: {onlyCommitsOwnChange: {}}
				rules: {
					onlyMergeApprovedChange: {
						allowedUsers: "user0@example.com"
						allowedRobots: "robot0@example.com"
					}
				}
				rules: {
					onlyModifiesFilesAndDirsRule: {
						name: "OnlyModifiesReleaseFiles"
						files: "filea"
						files: "fileb"
						dirs: "dira"
					}
				}
				rules: {revertOfCulprit: {}}
				notifications: {
					commentOrFileMonorailIssue: {
						components: "Test>Component"
							labels: "CommitLog-Audit-Violation"
							labels: "TBR-Violation"
					}
				}
			}
		}
	`
)

func createConfig(s string) *cpb.Config {
	// returns a RefConfig with all required fields.
	var cfg cpb.RefConfig
	proto.UnmarshalText(s, &cfg)

	return &cpb.Config{
		RefConfigs: map[string]*cpb.RefConfig{
			"fakeproject": &cfg,
		},
	}
}

// getConfigTestingContext generates a test context to allow use config.
func getConfigTestingContext(c context.Context, s string) context.Context {
	// Put content from sampleValidRefConfig into cachedCfg.
	c = caching.WithEmptyProcessCache(c)
	c = cfgclient.Use(c, cfgmem.New(map[config.Set]cfgmem.Files{
		"services/${appid}": {
			cachedCfg.Path: createConfig(s).String(),
		},
	}))
	return c
}

// MockClient is a mock client for testing config.Client.
type MockClient struct {
	// ExpectedRuleMap is the rule map that the mock client is expected to
	// return.
	ExpectedRuleMap map[string]*rules.RefConfig
}

// GetUpdatedRuleMap pretends to get rule map from LUCI-Config.
func (client *MockClient) GetUpdatedRuleMap(c context.Context) map[string]*rules.RefConfig {
	return client.ExpectedRuleMap
}
