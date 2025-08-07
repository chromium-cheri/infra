// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package runner defines the Runner interface and implementations.
package runner

import (
	"context"
	"fmt"
	"log"
)

// Runner interface for different commands.
type Runner interface {
	Run(context.Context) error
}

// RunCommand struct holds the parameters for the run command.
type RunCommand struct {
	Units      []string
	LSNexuses  []string
	Modes      []string
	Labservice string
}

// NewRunCommand creates a new RunCommand instance.
func NewRunCommand(units []string, lsnexuses []string, modes []string, labservice string) *RunCommand {
	r := &RunCommand{
		Units:      units,
		Modes:      modes,
		Labservice: labservice,
	}
	if len(lsnexuses) > 0 {
		r.LSNexuses = lsnexuses
	}
	return r
}

// Run executes the data conversion process.
func (r *RunCommand) Run(ctx context.Context) error {
	log.Println("Starting data conversion...")
	log.Printf("Units: %v\n", r.Units)
	if len(r.LSNexuses) > 0 {
		log.Printf("LSNexuses: %v\n", r.LSNexuses)
	}
	log.Printf("Modes: %v\n", r.Modes)
	log.Printf("Labservice: %s\n", r.Labservice)
	log.Println("Data conversion completed.")
	return nil
}

// HelpCommand struct for help command
type HelpCommand struct{}

// NewHelpCommand creates a new HelpCommand instance.
func NewHelpCommand() *HelpCommand {
	return &HelpCommand{}
}

// Run executes the help command.
func (h *HelpCommand) Run(ctx context.Context) error {
	log.Println("Printing help message...")
	fmt.Println("dt-converter tool\nSupported commands:\n  help: Prints this help message.\n  run: Executes the data conversion with specified parameters.")
	return nil
}
