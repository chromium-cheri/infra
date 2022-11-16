// Copyright 2022 The Chromium OS Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package acl

import (
	"context"
	"regexp"

	"infra/unifiedfleet/app/config"
)

type ACL struct {
	Match  *regexp.Regexp
	Groups []string
}

type ACLs []*ACL

var acls ACLs

func init() {
	acls = make([]*ACL, 0)
}

func Register(cfg *config.Config) {
	for _, acl := range cfg.Acls {
		add(acl.Match, acl.Groups)
	}
}

func add(path string, groups []string) {
	r := regexp.MustCompile(path)
	acls = append(acls, &ACL{
		Match:  r,
		Groups: groups,
	})
}

func Resolve(path string, ctx context.Context) []string {
	var groups []string
	for _, a := range acls {
		if a.Match.MatchString(path) {
			groups = a.Groups
		}
	}
	return groups
}
