// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/hardcoded/chromeinfra"

	"infra/cros/cmd/suite_scheduler/common"
	suschSubCommands "infra/cros/cmd/suite_scheduler/subcommands"
)

func getApplication(authOpts auth.Options, httpClient *http.Client) *subcommands.DefaultApplication {
	return &subcommands.DefaultApplication{
		Name:  "suite-scheduler",
		Title: "SuSch v1.5 golang implementation",
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			suschSubCommands.GetConfigParserCommand(authOpts),
			suschSubCommands.GetRunCommand(authOpts),
			authcli.SubcommandInfo(authOpts, "auth-info", false),
			authcli.SubcommandLogin(authOpts, "auth-login", false),
			authcli.SubcommandLogout(authOpts, "auth-logout", false),
		},
	}
}

type suiteSchedulerApplication struct {
	*subcommands.DefaultApplication
	stdoutLog *log.Logger
	stderrLog *log.Logger
}

func main() {
	opts := chromeinfra.DefaultAuthOptions()

	// Introduce gerrit scopes for accessing the config files
	gerritScopes := []string{
		gerrit.OAuthScope,
		auth.OAuthScopeEmail,
		auth.OAuthScopeIAM,
		// This scope is needed to access an internal repo. It does not mean
		// that the user is authenticated but it is the scope that is needed.
		"https://www.googleapis.com/auth/gerritcodereview",
	}
	opts.Scopes = append(opts.Scopes, gerritScopes...)

	authenticator := auth.NewAuthenticator(context.Background(), auth.SilentLogin, opts)
	httpClient, err := authenticator.Client()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	s := &suiteSchedulerApplication{
		getApplication(opts, httpClient),
		common.Stdout,
		common.Stderr}
	os.Exit(subcommands.Run(s, nil))
}
