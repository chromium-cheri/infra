// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tricium

import (
	"fmt"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/server/auth"
)

// ProjectIsKnown checks if the provided project is known to the Tricium service.
func (sc *ServiceConfig) ProjectIsKnown(project string) bool {
	for _, p := range sc.Projects {
		if p.Name == project {
			return true
		}
	}
	return false
}

// CanRequest checks the current user can make service requests for the project.
func (pc *ProjectConfig) CanRequest(c context.Context) (bool, error) {
	return pc.checkAcls(c, Acl_REQUESTER)
}

// CanRead checks the current user can read project results.
func (pc *ProjectConfig) CanRead(c context.Context) (bool, error) {
	return pc.checkAcls(c, Acl_READER)
}

func (pc *ProjectConfig) checkAcls(c context.Context, role Acl_Role) (bool, error) {
	var groups []string
	for _, acl := range pc.Acls {
		if acl.Role != role {
			continue
		}
		if acl.Group != "" {
			groups = append(groups, acl.Group)
		}
		if acl.Identity == string(auth.CurrentIdentity(c)) {
			return true, nil
		}
	}
	ok, err := auth.IsMember(c, groups...)
	if err != nil {
		return false, fmt.Errorf("failed to check member in group(s): %v", err)
	}
	return ok, nil
}

// LookupAnalyzer looks up the given analyzer in the project config.
func (pc *ProjectConfig) LookupAnalyzer(analyzer string) (*Analyzer, error) {
	return lookupAnalyzer(pc.Analyzers, analyzer)
}

// LookupAnalyzer looks up the given analyzer in the service config.
func (sc *ServiceConfig) LookupAnalyzer(analyzer string) (*Analyzer, error) {
	return lookupAnalyzer(sc.Analyzers, analyzer)
}

func lookupAnalyzer(analyzers []*Analyzer, analyzer string) (*Analyzer, error) {
	for _, a := range analyzers {
		if a.Name == "" {
			return nil, fmt.Errorf("found analyzer missing name, looking for analyze %s", analyzer)
		}
		if a.Name == analyzer {
			return a, nil
		}
	}
	return nil, nil
}

// SupportsPlatform checks if the analyzer has an implementation for the provided platform.
func (a *Analyzer) SupportsPlatform(platform string) bool {
	for _, i := range a.Impls {
		for _, p := range i.Platforms {
			if p == platform {
				return true
			}
		}
	}
	return false
}

// SupportsConfig checks if the analyzer has a config def matching the provided config.
func (a *Analyzer) SupportsConfig(config *Config) bool {
	for _, c := range a.ConfigDefs {
		if c.Name == config.Name {
			return true
		}
	}
	return false
}
