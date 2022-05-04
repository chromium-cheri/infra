package utilities

import (
	"fmt"

	"infra/libs/cipkg"
)

type BaseGenerator struct {
	Name         string
	Builder      string
	Args         []string
	Env          []string
	Dependencies []cipkg.Dependency
}

func (g *BaseGenerator) Generate(ctx *cipkg.BuildContext) (cipkg.Derivation, error) {
	var inputs, envs []string
	for _, dep := range g.Dependencies {
		drv, err := dep.Generate(ctx)
		if err != nil {
			return cipkg.Derivation{}, err
		}
		inputs = append(inputs, drv.ID())
		pkg := ctx.Storage.Add(drv)
		envs = append(envs, fmt.Sprintf("%s=%s", drv.Name, pkg.Directory()))
	}
	envs = append(envs, g.Env...)
	return cipkg.Derivation{
		Name:     g.Name,
		Platform: ctx.Platform.Build,
		Builder:  g.Builder,
		Args:     g.Args,
		Env:      envs,
		Inputs:   inputs,
	}, nil
}
