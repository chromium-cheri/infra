package python

import (
	_ "embed"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"

	"go.chromium.org/luci/cipd/client/cipd/ensure"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

type Versions struct {
	CPython    string
	VirtualENV string
}

//go:embed bootstrap.py
var pythonVenvBootstrapScript string

func WithWheels(v Versions, wheels cipkg.Generator) cipkg.Generator {
	cpython := &builtins.CIPDEnsure{
		Name: "cpython",
		Ensure: ensure.File{
			ServiceURL: chromeinfra.CIPDServiceURL,
			PackagesBySubdir: map[string]ensure.PackageSlice{
				"": {
					{PackageTemplate: "infra/3pp/tools/cpython3/${platform}", UnresolvedVersion: v.CPython},
				},
			},
		},
	}

	virtualenv := &builtins.CIPDEnsure{
		Name: "virtualenv",
		Ensure: ensure.File{
			ServiceURL: chromeinfra.CIPDServiceURL,
			PackagesBySubdir: map[string]ensure.PackageSlice{
				"": {
					{PackageTemplate: "infra/3pp/tools/virtualenv", UnresolvedVersion: v.VirtualENV},
				},
			},
		},
	}

	return &utilities.BaseGenerator{
		Name:    "python_venv",
		Builder: "{{.cpython}}/bin/python3",
		Args:    []string{"-c", pythonVenvBootstrapScript},
		Dependencies: []cipkg.Dependency{
			{Type: cipkg.DepsHostTarget, Generator: cpython},
			{Type: cipkg.DepsHostTarget, Generator: virtualenv},
			{Type: cipkg.DepsHostTarget, Generator: wheels},
		},
	}
}
