package stdenv

import (
	_ "embed"

	"infra/tools/buildenv/pkgs"
	"infra/tools/buildenv/pkgs/stdenv/bootstrap"
	"infra/tools/buildenv/types"
)

//go:embed stdenv_linux.sh
var stdenvBuildScript string

func StandardEnvironment() types.BuildStep {
	return &pkgs.GeneralBuildStep{
		Name:    "stdenv",
		Builder: "${bootstrap-busybox-binary}/busybox",
		Args:    []string{"sh", "-e", "-x", "-c", stdenvBuildScript},
		Dependencies: []types.BuildStep{
			bootstrap.BusyboxBinary(),
			bootstrap.PatchELFBinary(),
			bootstrap.MuslBinary(),
			bootstrap.GolangBinary(),
			bootstrap.SkopeoSource(),
			bootstrap.UmociSource(),
			bootstrap.OCIRuntimeToolsSource(),
			bootstrap.RuncBinary(),
		},
		Outputs: []string{"bin"},
	}
}
