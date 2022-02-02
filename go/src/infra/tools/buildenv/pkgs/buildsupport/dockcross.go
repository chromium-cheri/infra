package buildsupport

import (
	_ "embed"
	"fmt"
	"infra/tools/buildenv/pkgs"
	"infra/tools/buildenv/pkgs/stdenv"
	"infra/tools/buildenv/types"
)

type Dockcross struct {
	Name         string
	Platform     string
	Command      string
	Env          []string
	Dependencies []types.BuildStep
	Outputs      []string

	derivation *types.Derivation
}

//go:embed dockcross.sh
var dockcrossScript string

func (dc *Dockcross) Evaluate(storageDir string) (closure types.DerivationClosure, err error) {
	gb := &pkgs.GeneralBuildStep{
		Name:    dc.Name,
		Builder: "${stdenv}/bin/sh",
		Args:    []string{"-e", "-x", "-c", dockcrossScript},
		Env: append([]string{
			fmt.Sprintf("DERIVATION_STORAGE_DIR=%s", storageDir),
			fmt.Sprintf("DOCKCROSS_CMD=%s", dc.Command),
		}, dc.Env...),
		Dependencies: append([]types.BuildStep{
			stdenv.StandardEnvironment(),
			&FetchDocker{
				Name:        "dockcross-image",
				ImageName:   "docker://registry.hub.docker.com/dockcross/linux-x64:20211108-79e9940",
				ImageDigest: "sha256:567db1889ff941850f522c3e1e461fafe614e89429ae9be4d86bb97063d9d48c",
			},
		}, dc.Dependencies...),
		Outputs: dc.Outputs,
	}
	if closure, err = gb.Evaluate(storageDir); err != nil {
		return
	}
	d := gb.Derivation()
	dc.derivation = &d
	return
}

func (dc *Dockcross) Derivation() types.Derivation {
	return *dc.derivation
}
