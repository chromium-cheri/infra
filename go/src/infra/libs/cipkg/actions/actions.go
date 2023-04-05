// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package actions

import (
	"context"
	"fmt"
	"infra/libs/cipkg/actions/internal"
	"io"
)

// Action is the atomic level of a build step. Because actions are using its
// content to determine if the output will be different, it should maintain
// best-effort reproducibility to keep results consistent.
type Action interface {
	GetInputs() []string

	// Action will be converted to derivation internally. This makes sure actions
	// can't be defined outside the module.
	toDerivation() Derivation
}

// GetID calculates the hash ID of the Action.
func GetID(a Action) string {
	return a.toDerivation().ID()
}

type ExecutionContext struct {
	OutputDir  string
	WorkingDir string

	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer

	context.Context
}

// Execute(...) is the only way to execute an action. It will convert the
// action to the derivation internally and execute only based on information
// presented in the derivation.
func Execute(ctx *ExecutionContext, a Action) (Derivation, error) {
	d := a.toDerivation()
	switch c := d.raw.Action.(type) {
	case *internal.Derivation_Command:
		if err := executeCommand(ctx, c.Command); err != nil {
			return Derivation{}, err
		}
	case *internal.Derivation_Files:
		if err := executeFiles(ctx, c.Files); err != nil {
			return Derivation{}, err
		}
	default:
		return Derivation{}, fmt.Errorf("unknown builder: %s", d)
	}
	return d, nil
}

// Metadata is a wrapper for actions which is used for carrying extra
// information on existing actions.
type Metadata[T any] struct {
	data T
	Action
}

func (m *Metadata[T]) Data() T {
	return m.data
}

func WithMetadata[T any](data T, a Action) *Metadata[T] {
	return &Metadata[T]{
		data:   data,
		Action: a,
	}
}
