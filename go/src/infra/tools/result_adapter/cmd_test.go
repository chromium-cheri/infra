// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"io"
	"testing"

	"go.chromium.org/luci/common/logging/gologger"
)

// TestCmd is a smoke test for the subcommand code. It just runs it to make sure
// it doesn't panic.
func TestCmd(t *testing.T) {
	for _, sub := range makeApp(ctxDiscardLogs).Commands {
		if sub.CommandRun == nil {
			continue
		}
		t.Run(sub.Name(), func(t *testing.T) {
			runApp(makeApp(ctxDiscardLogs), []string{sub.Name()})
		})
	}
}

func ctxDiscardLogs(ctx context.Context) context.Context {
	logCfg := gologger.LoggerConfig{
		Format: `%{message}`,
		Out:    io.Discard,
	}
	return logCfg.Use(ctx)
}
