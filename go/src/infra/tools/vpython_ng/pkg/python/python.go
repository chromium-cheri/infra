package python

import (
	_ "embed"
	"path/filepath"
	"runtime"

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

type Environment struct {
	cpython    cipkg.Generator
	virtualenv cipkg.Generator
}

func NewEnvironment(v Versions) *Environment {
	return &Environment{
		cpython: &builtins.CIPDEnsure{
			Name: "cpython",
			Ensure: ensure.File{
				ServiceURL: chromeinfra.CIPDServiceURL,
				PackagesBySubdir: map[string]ensure.PackageSlice{
					"": {
						{PackageTemplate: "infra/3pp/tools/cpython3/${platform}", UnresolvedVersion: v.CPython},
					},
				},
			},
		},
		virtualenv: &builtins.CIPDEnsure{
			Name: "virtualenv",
			Ensure: ensure.File{
				ServiceURL: chromeinfra.CIPDServiceURL,
				PackagesBySubdir: map[string]ensure.PackageSlice{
					"": {
						{PackageTemplate: "infra/3pp/tools/virtualenv", UnresolvedVersion: v.VirtualENV},
					},
				},
			},
		},
	}
}

//go:embed pep425tags.py
var pythonPep425TagsScript string

func (e *Environment) Pep425Tags() cipkg.Generator {
	// Generate an empty virtual environment to probe the pep425tags
	empty := &utilities.BaseGenerator{
		Name:    "python_venv",
		Builder: Python3("{{.cpython}}"),
		Args:    []string{"-c", pythonVenvBootstrapScript},
		Dependencies: []cipkg.Dependency{
			{Type: cipkg.DepsHostTarget, Generator: e.cpython},
			{Type: cipkg.DepsHostTarget, Generator: e.virtualenv},
		},
	}
	return &utilities.BaseGenerator{
		Name:    "python_pep425tags",
		Builder: Python3("{{.python_venv}}"),
		Args:    []string{"-c", pythonPep425TagsScript},
		Dependencies: []cipkg.Dependency{
			{Type: cipkg.DepsHostTarget, Generator: empty},
		},
	}
}

//go:embed bootstrap.py
var pythonVenvBootstrapScript string

func (e *Environment) WithWheels(wheels cipkg.Generator) cipkg.Generator {
	return &utilities.BaseGenerator{
		Name:    "python_venv",
		Builder: Python3("{{.cpython}}"),
		Args:    []string{"-c", pythonVenvBootstrapScript},
		Dependencies: []cipkg.Dependency{
			{Type: cipkg.DepsHostTarget, Generator: e.cpython},
			{Type: cipkg.DepsHostTarget, Generator: e.virtualenv},
			{Type: cipkg.DepsHostTarget, Generator: wheels},
		},
	}
}

func Python3(path string) string {
	if runtime.GOOS == "windows" {
		return filepath.Join(path, "Scripts", "python3.exe")
	}
	return filepath.Join(path, "bin", "python3")
}
