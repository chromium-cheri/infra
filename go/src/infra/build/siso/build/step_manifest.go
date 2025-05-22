// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
)

type stepManifest struct {
	cmdline        string
	rspfileContent string
	cmdHash        []byte

	inputs   []string
	outputs  []string
	edgeHash []byte
}

func newStepManifest(ctx context.Context, b *Builder, stepDef StepDef) *stepManifest {
	cmdline := stepDef.Binding("command")
	rspfileContent := stepDef.Binding("rspfile_content")
	inputs := stepDef.Inputs(ctx)
	outputs := stepDef.Outputs(ctx)
	return &stepManifest{
		cmdline:        cmdline,
		rspfileContent: rspfileContent,
		cmdHash:        calculateCmdHash(cmdline, rspfileContent),
		inputs:         inputs,
		outputs:        outputs,
		edgeHash:       calculateEdgeHash(inputs, outputs),
	}
}

func calculateCmdHash(cmdline, rspfileContent string) []byte {
	h := sha256.New()
	fmt.Fprint(h, cmdline)
	if rspfileContent != "" {
		fmt.Fprint(h, rspfileContent)
	}
	return h.Sum(nil)
}

func calculateEdgeHash(inputs, outputs []string) []byte {
	h := sha256.New()
	for _, fname := range slices.Concat(inputs, outputs) {
		fmt.Fprintln(h, fname)
	}
	return h.Sum(nil)
}
