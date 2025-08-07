// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package converter implements the data conversion logic.
package converter

import (
	"context"
	"log"

	"go.chromium.org/infra/cros/cmd/cft/dt-converter/internal/interfaces"
)

// Converter struct holds the parameters for the data conversion.
type Converter struct {
	Units     []string
	LSNexuses []string
	Mode      string
}

// New creates a new Converter instance.
func New(units []string, lsnexuses []string, mode string) interfaces.Runner {
	return &Converter{
		Units:     units,
		LSNexuses: lsnexuses,
		Mode:      mode,
	}
}

// Run executes the data conversion process.
func (c *Converter) Run(ctx context.Context) error {
	log.Println("Starting data conversion...")
	log.Printf("Units: %v\n", c.Units)
	log.Printf("LSNexuses: %v\n", c.LSNexuses)
	log.Printf("Mode: %s\n", c.Mode)
	log.Println("Data conversion completed.")
	return nil
}
