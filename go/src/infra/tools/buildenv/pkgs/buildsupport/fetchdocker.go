package buildsupport

import (
	_ "embed"
	"fmt"

	"infra/tools/buildenv/pkgs"
	"infra/tools/buildenv/pkgs/stdenv"
	"infra/tools/buildenv/types"
)

type FetchDocker struct {
	Name        string
	Platform    string
	ImageName   string
	ImageDigest string

	derivation *types.Derivation
}

//go:embed fetchdocker.sh
var fetchDockerScript string

func (f *FetchDocker) Evaluate(storageDir string) (closure types.DerivationClosure, err error) {
	gb := &pkgs.GeneralBuildStep{
		Name:    f.Name,
		Builder: "${stdenv}/bin/sh",
		Args:    []string{"-e", "-x", "-c", fetchDockerScript},
		Env: []string{
			fmt.Sprintf("IMAGE_NAME=%s", f.ImageName),
			fmt.Sprintf("IMAGE_DIGEST=%s", f.ImageDigest),
			fmt.Sprintf("DERIVATION_STORAGE_DIR=%s", storageDir),
		},
		Dependencies: []types.BuildStep{
			stdenv.StandardEnvironment(),
		},
	}
	if closure, err = gb.Evaluate(storageDir); err != nil {
		return
	}
	d := gb.Derivation()
	f.derivation = &d
	return
}

func (f *FetchDocker) Derivation() types.Derivation {
	return *f.derivation
}
