package pkgs

import (
	"fmt"
	"os"
	"strings"

	"infra/tools/buildenv/types"
)

type GeneralBuildStep struct {
	Name         string
	Platform     string
	Builder      string
	Args         []string
	Env          []string
	Dependencies []types.BuildStep
	Outputs      []string

	derivation *types.Derivation
}

func (b *GeneralBuildStep) Evaluate(storageDir string) (closure types.DerivationClosure, err error) {
	depIDSet := make(map[types.DerivationID]struct{})
	drvNameToID := make(map[string]types.DerivationID)
	var ids, envs, args []string
	var deps, binPaths, ldPaths, pkgConfigPaths []string

	for _, dep := range b.Dependencies {
		drvs, err := dep.Evaluate(storageDir)
		if err != nil {
			return nil, fmt.Errorf("evaluate %s failed: %w", b.Name, err)
		}

		drv := dep.Derivation()
		id := drv.ID()
		drvNameToID[drv.Name] = id

		// Inputs Only includes direct deps
		ids = append(ids, string(id))

		// Add env for referencing derivation's content using name
		envs = append(envs, fmt.Sprintf("%s=${%s}", drv.Name, drv.Name))

		// Collect all deps
		deps = append(deps, fmt.Sprintf("${%s}", drv.Name))

		// Handling special output dirs
		for _, out := range drv.Outputs {
			switch out {
			case "bin":
				binPaths = append(binPaths, fmt.Sprintf("${%s}/bin", drv.Name))
			case "lib":
				ldPaths = append(ldPaths, fmt.Sprintf("${%s}/lib", drv.Name))
				pkgConfigPaths = append(pkgConfigPaths, fmt.Sprintf("${%s}/lib/pkgconfig", drv.Name))
			}
		}

		// Collet all direct and inderect deps
		for _, drv := range drvs {
			id := drv.ID()
			if _, ok := depIDSet[id]; ok {
				continue
			}
			depIDSet[id] = struct{}{}
			closure = append(closure, drv)
		}
	}
	envs = append(envs, fmt.Sprintf("BUILDENV_DEPS=%s", strings.Join(deps, ":")))
	envs = append(envs, fmt.Sprintf("PATH=%s", strings.Join(binPaths, ":")))
	envs = append(envs, fmt.Sprintf("BUILDENV_LD_LIBRARY_PATH=%s", strings.Join(ldPaths, ":")))
	envs = append(envs, fmt.Sprintf("BUILDENV_PKG_CONFIG_PATH=%s", strings.Join(pkgConfigPaths, ":")))
	envs = append(envs, b.Env...)

	// Expand drv name expr
	f := func(name string) string {
		if id, ok := drvNameToID[name]; ok {
			return id.DataPath(storageDir)
		}
		return fmt.Sprintf("${%s}", name)
	}

	builder := os.Expand(b.Builder, f)
	for i, e := range envs {
		envs[i] = os.Expand(e, f)
	}
	for _, a := range b.Args {
		args = append(args, os.Expand(a, f))
	}

	b.derivation = &types.Derivation{
		Name:    b.Name,
		Builder: builder,
		Args:    args,
		Env:     envs,
		Inputs:  ids,
		Outputs: b.Outputs,
	}
	closure = append(closure, *b.derivation)
	return closure, nil
}

func (b *GeneralBuildStep) Derivation() types.Derivation {
	return *b.derivation
}
