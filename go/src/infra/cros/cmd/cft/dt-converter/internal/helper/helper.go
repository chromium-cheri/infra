// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package helper

import (
	"context"
	"fmt"
	"log"
)

// HelpCommand struct for help command
type HelpCommand struct{}

// NewHelpCommand creates a new HelpCommand instance.
func New() *HelpCommand {
	return &HelpCommand{}
}

// Run executes the help command.
func (h *HelpCommand) Run(ctx context.Context) error {
	log.Println("Printing help message...")
	fmt.Println("dt-converter tool\nSupported commands:\n  help: Prints this help message.\n  run: Executes the data conversion with specified parameters.")
	return nil
}
