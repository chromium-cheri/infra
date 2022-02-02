package main

import (
	"context"
	"log"

	"infra/tools/buildenv"
	"infra/tools/buildenv/pkgs/buildsupport"
	"infra/tools/buildenv/pkgs/development/libraries"
	"infra/tools/buildenv/types"

	"go.chromium.org/luci/common/system/filesystem"
)

func main() {
	var flags buildenv.Flags

	target := &buildsupport.RuntimeBundle{
		Name: "env_test",
		Dependencies: []types.BuildStep{
			libraries.Curl(),
		},
	}
	if err := buildenv.MainImpl(context.Background(), &flags, target); err != nil {
		log.Fatalf("build target failed: %v", err)
	}
	log.Println(target.Derivation().ID().DataPath(flags.RootDir.Storage()))

	filesystem.RemoveAll(flags.RootDir.Temp())
}
