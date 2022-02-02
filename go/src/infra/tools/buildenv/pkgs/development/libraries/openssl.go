package libraries

import (
	"crypto"

	"infra/tools/buildenv/pkgs/buildsupport"
	"infra/tools/buildenv/types"
)

func OpenSSL() types.BuildStep {
	return &buildsupport.StandardBuild{
		Name: "openssl",
		Source: buildsupport.Source{
			URL:           "https://www.openssl.org/source/openssl-1.1.1j.tar.gz",
			HashAlgorithm: crypto.SHA256,
			HashString:    "aaf2fcb575cdf6491b98ab4829abf78a3dec8402b8b81efc8f23c00d443981bf",
		},
		Phases: buildsupport.StandardBuildPhases{
			Configure: `./Configure -lpthread --prefix="${out}" linux-${CROSS_TRIPLE%%-*}`,
		},
		Outputs: []string{"bin", "lib"},
	}
}
