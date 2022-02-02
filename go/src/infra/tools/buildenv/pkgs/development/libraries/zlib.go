package libraries

import (
	"crypto"

	"infra/tools/buildenv/pkgs/buildsupport"
	"infra/tools/buildenv/types"
)

func Zlib() types.BuildStep {
	return &buildsupport.StandardBuild{
		Name: "zlib",
		Source: buildsupport.Source{
			URL:           "https://zlib.net/zlib-1.2.11.tar.gz",
			HashAlgorithm: crypto.SHA256,
			HashString:    "c3e5e9fdd5004dcb542feda5ee4f0ff0744628baf8ed2dd5d66f8ca1197cb1a1",
		},
		Outputs: []string{"lib"},
	}
}
