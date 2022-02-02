package libraries

import (
	"crypto"

	"infra/tools/buildenv/pkgs/buildsupport"
	"infra/tools/buildenv/types"
)

func Curl() types.BuildStep {
	return &buildsupport.StandardBuild{
		Name: "curl",
		Source: buildsupport.Source{
			URL:           "https://curl.se/download/curl-7.59.0.tar.gz",
			HashAlgorithm: crypto.SHA256,
			HashString:    "099d9c32dc7b8958ca592597c9fabccdf4c08cfb7c114ff1afbbc4c6f13c9e9e",
		},
		Dependencies: []types.BuildStep{
			Libidn2(),
			OpenSSL(),
			Zlib(),
		},
		Outputs: []string{"bin", "lib"},
	}
}
