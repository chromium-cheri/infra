package lucienv

import (
	"infra/tools/buildenv/builtins"
	"infra/tools/buildenv/types"

	"go.chromium.org/luci/cipd/common"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

func Vpython() types.BuildStep {
	return &builtins.CIPDEnsure{
		Name: "vpython",
		Packages: common.PinSliceBySubdir{
			"bin": {
				{PackageName: "infra/tools/luci/vpython/linux-amd64", InstanceID: "oBumqkGvE9NqLjFpm64H6g1x3ONk44RyRwnRr0_vNEcC"},
			},
			"": {
				{PackageName: "infra/3pp/tools/cpython3/linux-amd64", InstanceID: "8NRhQYqSx3Ogttkun5rl2iLOUcmOuG29xpicDnkvhdYC"},
				{PackageName: "infra/3pp/tools/go/linux-amd64", InstanceID: "IteLhaHOvjkLD5HF4Wj8dkmDbCknqhZ-jGdQgIo8MmUC"},
			},
		},
		ServiceURL: chromeinfra.CIPDServiceURL,
		Outputs:    []string{"bin"},
	}
}
