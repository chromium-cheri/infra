// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"context"
	"fmt"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/maruel/subcommands"
	"google.golang.org/api/option"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cmd/mallet/internal/cmd/tasks/ethernethook"
	"go.chromium.org/infra/cmd/mallet/internal/site"
	"go.chromium.org/infra/cmdsupport/cmdlib"
)

// EthernetHook does nothing, but eventually it will print all the ethernet events for a single
// day as a convenient list of protos.
var EthernetHook = &subcommands.Command{
	UsageLine: "ethernet-hook",
	ShortDesc: "ethernet-hook",
	LongDesc:  `ethernet-hook prints ethernet hook events for a single day.`,
	CommandRun: func() subcommands.CommandRun {
		c := &ethernetHookRun{}
		c.authFlags.Register(&c.Flags, site.EthernetHookCallbackOptions)
		c.commonFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.bucket, "bucket", "chromeos-test-logs", "the base GS bucket to check for logs")
		c.Flags.StringVar(&c.prefix, "prefix", "", "prefix of the objects in question")
		c.Flags.StringVar(&c.delimiter, "delimiter", "", "delimiter of the objects in question")
		return c
	},
}

// ethernetHookRun is the ethernethook command.
type ethernetHookRun struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	// Add a default bucket.
	bucket string

	// The prefix of the Google Storage object within the Google Storage bucket.
	prefix string

	// The limit controls what kinds of results are returned: prefixes or full results.
	delimiter string
}

// Run runs the ethernet hook command.
func (c *ethernetHookRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if c.commonFlags.Verbose {
		ctx = logging.SetLevel(ctx, logging.Debug)
	}
	if err := c.innerRun(ctx, a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// Print out ethernet-hook-related records.
func (c *ethernetHookRun) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	options, err := c.authFlags.Options()
	if err != nil {
		return errors.Fmt("failed to get auth options: %w", err)
	}
	authenticator := auth.NewAuthenticator(ctx, auth.InteractiveLogin, options)
	httpClient, err := authenticator.Client()
	if err != nil {
		return errors.Fmt("failed to set up http client: %w", err)
	}
	email, err := authenticator.GetEmail()
	if err != nil {
		return errors.Fmt("failed to get email: %w", err)
	}
	tokenSource, err := authenticator.TokenSource()
	if err != nil {
		return errors.Fmt("failed to get token source: %w", err)
	}
	rawStorageClient, err := storage.NewClient(
		ctx,
		option.WithHTTPClient(httpClient),
		option.WithTokenSource(tokenSource),
		option.WithScopes(options.Scopes...),
	)
	if err != nil {
		return errors.Fmt("failed to set up storage client as %q: %w", email, err)
	}
	storageClient, err := ethernethook.NewExtendedGSClient(rawStorageClient)
	if err != nil {
		return errors.Fmt("failed to wrap storage client: %w", err)
	}

	gsURL := fmt.Sprintf("gs://%s/%s", c.bucket, c.prefix)
	sections := storageClient.CountSections(gsURL)
	switch sections {
	case 0:
		return errors.Fmt("query %q is not even close to right", gsURL)
	case 1:
		return errors.Fmt("query %q has a bucket but no builder, channel, or date", gsURL)
	case 2:
		return errors.Fmt("query %q has a bucket and a builder but no channel or date", gsURL)
	case 3:
		return errors.Fmt("query %q has a bucket, a builder, and a channel, but no date", gsURL)
	case 4:
		// Scan a day, list the buckets in there up to a limit of 40.
		const scanLimit = 40
		it := storageClient.Ls(ctx, c.bucket, &storage.Query{
			Delimiter:                "/",
			Prefix:                   storageClient.EnsureTrailingSlash(c.prefix),
			IncludeTrailingDelimiter: true,
		})
		var state ethernethook.LsState
		for range scanLimit {
			if ok := it(&state); !ok {
				break
			}
			fmt.Fprintf(a.GetOut(), "%s\n", storageClient.ExpandName(c.bucket, state.Attrs))
		}
		return errors.WrapIf(state.Err, "processing gsURL %q", gsURL)
	}

	d, err := ethernethook.NewSingleTaskDownloader(c.bucket, c.prefix)
	if err != nil {
		return errors.Fmt("initializing: %w", err)
	}

	if err := d.ProcessTask(ctx, storageClient); err != nil {
		return errors.Fmt("finding paths: %w", err)
	}

	for _, value := range d.OutputArr {
		fmt.Fprintf(a.GetOut(), "%s %q\n", value.Name, value.GSURL)
		lines := strings.Split(value.Content, "\n")
		for _, line := range lines {
			fmt.Fprintf(a.GetOut(), "\t%q\n", line)
		}
	}

	return nil
}
