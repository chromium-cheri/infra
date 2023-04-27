// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package megadrone implements a megadrone agent, which manages a static set of Swarming bots.
// Unlike agent, it does not talk to drone queen to get DUT assignments.
package megadrone

import (
	"context"
	"infra/cmd/drone-agent/internal/bot"
	"infra/cmd/drone-agent/internal/draining"
)

type Agent struct {
	// WorkingDir is used for Swarming bot working dirs.  It is
	// the caller's responsibility to create this.
	WorkingDir string
	// StartBotFunc is used to start Swarming bots.
	// This must be set.
	StartBotFunc func(bot.Config) (bot.Bot, error)

	// logger is used for agent logging.  If nil, use the log package.
	logger logger
}

// logger defines the logging interface used by the package.
type logger interface {
	Printf(string, ...interface{})
}

func NewAgent() (*Agent, error) {}

// Run runs the agent until it is canceled via the context.
func (a *Agent) Run(ctx context.Context) {
	a.log("Agent starting")
	for {
		if draining.IsDraining(ctx) || ctx.Err() != nil {
			a.log("Agent exited")
			return
		}
		if err := a.runOnce(ctx); err != nil {
			a.log("Lost drone assignment: %v", err)
		}
	}
}
