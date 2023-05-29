// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"context"

	"infra/libs/cipkg_new/core"

	"go.chromium.org/luci/common/errors"
)

// Generator is the interface for generating actions.
type Generator interface {
	Generate(ctx *Context) (*core.Action, error)
}

// Context is the context for generating actions.
type Context struct {
	// Platforms includes (build, host, target) cross-compile tuple.
	Platforms Platforms
	context.Context
}

// WithPlatform returns a BuildContext with Platforms replaced by the argument.
// This is useful for building dependencies based on their dependency types.
func (ctx *Context) WithPlatform(plats Platforms) *Context {
	return &Context{
		Platforms: plats,
		Context:   ctx,
	}
}

var (
	ErrUnknowDependencyType = errors.New("unknown dependency type")
)

// Different dependency types are used to calculate dependency's cross-compile
// platform from the dependent's.
type DependencyType int

func (t DependencyType) String() string {
	switch t {
	case DepsBuildBuild:
		return "depsBuildBuild"
	case DepsBuildHost:
		return "depsBuildHost"
	case DepsBuildTarget:
		return "depsBuildTarget"
	case DepsHostHost:
		return "depsHostHost"
	case DepsHostTarget:
		return "depsHostTarget"
	case DepsTargetTarget:
		return "depsTargetTarget"
	default:
		return "depsUnknown"
	}
}

const (
	DepsUnknown DependencyType = iota
	DepsBuildBuild
	DepsBuildHost
	DepsBuildTarget
	DepsHostHost
	DepsHostTarget
	DepsTargetTarget
	DepsMaxNum
)

type Dependency struct {
	Generator Generator
	Type      DependencyType
	Runtime   bool
}

func (dep *Dependency) Generate(ctx *Context) (*core.Action, error) {
	var plats Platforms
	switch dep.Type {
	case DepsBuildBuild:
		plats = Platforms{ctx.Platforms.Build, ctx.Platforms.Build, ctx.Platforms.Build}
	case DepsBuildHost:
		plats = Platforms{ctx.Platforms.Build, ctx.Platforms.Build, ctx.Platforms.Host}
	case DepsBuildTarget:
		plats = Platforms{ctx.Platforms.Build, ctx.Platforms.Build, ctx.Platforms.Target}
	case DepsHostHost:
		plats = Platforms{ctx.Platforms.Build, ctx.Platforms.Host, ctx.Platforms.Host}
	case DepsHostTarget:
		plats = Platforms{ctx.Platforms.Build, ctx.Platforms.Host, ctx.Platforms.Target}
	case DepsTargetTarget:
		plats = Platforms{ctx.Platforms.Build, ctx.Platforms.Target, ctx.Platforms.Target}
	default:
		return nil, ErrUnknowDependencyType
	}
	return dep.Generator.Generate(ctx.WithPlatform(plats))
}
