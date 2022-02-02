package libraries

import (
	"crypto"

	"infra/tools/buildenv/pkgs/buildsupport"
	"infra/tools/buildenv/types"
)

func Libidn2() types.BuildStep {
	return &buildsupport.StandardBuild{
		Name: "libidn2",
		Source: buildsupport.Source{
			URL:           "https://ftp.gnu.org/gnu/libidn/libidn2-2.0.4.tar.gz",
			HashAlgorithm: crypto.SHA256,
			HashString:    "644b6b03b285fb0ace02d241d59483d98bc462729d8bb3608d5cad5532f3d2f0",
		},
		Outputs: []string{"bin", "lib"},
	}
}
