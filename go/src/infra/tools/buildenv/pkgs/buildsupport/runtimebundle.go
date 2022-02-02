package buildsupport

import (
	_ "embed"

	"infra/tools/buildenv/pkgs"
	"infra/tools/buildenv/pkgs/stdenv"
	"infra/tools/buildenv/types"
)

//go:embed runtimebundle.sh
var runtimeBundleScript string

type RuntimeBundle struct {
	Name         string
	Platform     string
	Dependencies []types.BuildStep

	derivation *types.Derivation
}

func (rb *RuntimeBundle) Evaluate(storageDir string) (closure types.DerivationClosure, err error) {
	gb := &pkgs.GeneralBuildStep{
		Name:    rb.Name,
		Builder: "${stdenv}/bin/sh",
		Args:    []string{"-e", "-x", "-c", runtimeBundleScript},
		Dependencies: append([]types.BuildStep{
			stdenv.StandardEnvironment(),
		}, rb.Dependencies...),
	}
	if closure, err = gb.Evaluate(storageDir); err != nil {
		return
	}
	d := gb.Derivation()
	rb.derivation = &d
	return
}

func (rb *RuntimeBundle) Derivation() types.Derivation {
	return *rb.derivation
}
