// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cipkg

import (
	"fmt"
	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"os"
	"strings"
	"text/template"

	"go.chromium.org/luci/common/system/environ"
)

type BaseDependency struct {
	Runtime   bool
	Type      builds.DependencyType
	Generator builds.Generator
}

type BaseGenerator struct {
	Args         []string
	Env          environ.Env
	Dependencies []BaseDependency

	Metadata PackageMetadata
}

func (g *BaseGenerator) Generate(ctx *builds.BuildContext) (actions.Action, error) {
	// Generate dependencies' derivation
	var inputs, rDeps []string
	dirs := make(map[string]string)
	envDeps := make(map[string][]string)
	for _, dep := range g.Dependencies {
		d := &builds.Dependency{
			Type:      dep.Type,
			Generator: dep.Generator,
		}
		pkg, err := d.Generate(ctx)
		if err != nil {
			return nil, err
		}

		inputs = append(inputs, pkg.ID())
		dirs[pkg.Name()] = pkg.Directory()
		envDeps[d.Type.String()] = append(envDeps[d.Type.String()], pkg.Directory())
		if dep.Runtime {
			rDeps = append(rDeps, pkg.ID())
		}

	}

	// Render templates for Builder, Args, Env
	tmpl := template.New("base").Option("missingkey=error")
	args, err := renderAll(tmpl, "arg", g.Args, dirs)
	if err != nil {
		return nil, err
	}
	envStrings, err := renderAll(tmpl, "env", g.Env.Sorted(), dirs)
	if err != nil {
		return nil, err
	}
	env := environ.New(envStrings)

	// Add dependencies' environment variables. Iterate through dependency types
	// to ensure a deterministic order.
	for i := builds.DepsUnknown; i < builds.DepsMaxNum; i++ {
		e := i.String()
		if deps, ok := envDeps[e]; ok {
			env.Set(e, strings.Join(deps, string(os.PathListSeparator)))
		}
	}

	m := g.Metadata
	m.Dependencies = append(rDeps, m.Dependencies...)
	return actions.WithMetadata(m, &actions.Command{
		Args:     args,
		Env:      env,
		Platform: ctx.Platforms.Build,
		Inputs:   inputs,
	}), nil
}

func renderAll(tmpl *template.Template, prefix string, raw []string, data interface{}) ([]string, error) {
	var ret []string
	for i, r := range raw {
		a, err := render(tmpl.New(fmt.Sprintf("%s_%d", prefix, i)), r, data)
		if err != nil {
			return nil, err
		}
		ret = append(ret, a)
	}
	return ret, nil
}

func render(tmpl *template.Template, raw string, data interface{}) (string, error) {
	t, err := tmpl.Parse(raw)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := t.Execute(&b, data); err != nil {
		return "", err
	}
	return b.String(), nil
}
