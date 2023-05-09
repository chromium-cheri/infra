// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command crosfleet is a Chrome OS hardware test lab tool.
package main

import (
	
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

func getApplication(authOpts auth.Options) *subcommands.DefaultApplication {
	return &subcommands.DefaultApplication{
		Name:  "labsteak",
		Title: "labsteak proof-of-concept",
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			GetLabsteak(authOpts),
			authcli.SubcommandInfo(authOpts, "auth-info", false),
			authcli.SubcommandLogin(authOpts, "auth-login", false),
			authcli.SubcommandLogout(authOpts, "auth-logout", false),
		},
	}
}


func main() {
	opts := chromeinfra.DefaultAuthOptions()
	opts.Scopes = []string{
		gerrit.OAuthScope,
		auth.OAuthScopeEmail,
		"https://www.googleapis.com/auth/devstorage.full_control"}

	app := getApplication(opts)
	os.Exit(subcommands.Run(app, nil))
}




