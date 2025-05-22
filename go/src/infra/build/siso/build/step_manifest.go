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
	inputs := stepInputs(ctx, b, stepDef)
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

func stepInputs(ctx context.Context, b *Builder, stepDef StepDef) []string {
	seen := make(map[string]bool)
	var inputs []string
	for _, in := range stepDef.Inputs(ctx) {
		if seen[in] {
			continue
		}
		seen[in] = true
		inputs = append(inputs, in)
	}
	depsIter, err := stepDef.DepInputs(ctx)
	if err != nil {
		return inputs
	}
	depsIter(func(in string) bool {
		if seen[in] {
			return true
		}
		seen[in] = true
		inputs = append(inputs, in)
		return true
	})
	return inputs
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
