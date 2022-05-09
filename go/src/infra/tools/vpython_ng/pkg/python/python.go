package python

import (
	"fmt"
	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"
	"regexp"

	"go.chromium.org/luci/cipd/client/cipd/ensure"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

type Versions struct {
	CPython    string
	VirtualENV string
}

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
		Builder: builtins.CommandsBuilder,
		Args: []string{
			// TODO: This won't work for windows.
			// Maybe we should use subprocess inside python to have a self-contained
			// bootstrap process?
			`"${cpython}/bin/python3" "${virtualenv}/virtualenv-${virtualenv_version}/virtualenv.py" --no-download --always-copy "${out}"`,
			`"${out}/bin/pip3" install --isolated --compile --no-index --find-links "${wheels}/wheels" --requirement "${wheels}/requirements.txt"`,
		},
		Dependencies: []cipkg.Dependency{
			{Type: cipkg.DepsHostTarget, Generator: cpython},
			{Type: cipkg.DepsHostTarget, Generator: virtualenv},
			{Type: cipkg.DepsHostTarget, Generator: wheels},
		},
		Env: []string{
			fmt.Sprintf("virtualenv_version=%s", extractVersion(v.VirtualENV)),
		},
	}
}

// We want to parse the upstream version from the package version:
// e.g. 3.8.10 from version:2@3.8.10.chromium.24.
// Can be removed if we use subprocess inside python to execute commands.
var versionRegexp = regexp.MustCompile(`^version:[\d]+@([\d.]+)(?:.chromium.[0-9]+)?$`)

func extractVersion(ver string) string {
	return versionRegexp.FindStringSubmatch(ver)[1]
}
