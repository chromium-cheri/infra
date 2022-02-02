package buildsupport

import (
	"crypto"
	"embed"
	"fmt"
	"reflect"

	"infra/tools/buildenv/builtins"
	"infra/tools/buildenv/types"
)

type StandardBuildPhases struct {
	PreUnpack    string
	Unpack       string
	Patch        string
	PreConfigure string
	Configure    string
	PreBuild     string
	Build        string
	PreInstall   string
	Install      string
	Fixup        string
}

func (ps *StandardBuildPhases) Env() (env []string) {
	v := reflect.Indirect(reflect.ValueOf(ps))
	for i := 0; i < v.Type().NumField(); i++ {
		if v.Field(i).IsZero() {
			continue
		}
		env = append(env, fmt.Sprintf("%sPhase=%s", v.Type().Field(i).Name, v.Field(i).String()))
	}
	return
}

type Source struct {
	URL           string
	HashAlgorithm crypto.Hash
	HashString    string
}

type StandardBuild struct {
	Name         string
	Platform     string
	Source       Source
	Phases       StandardBuildPhases
	Dependencies []types.BuildStep
	Outputs      []string

	derivation *types.Derivation
}

var (
	//go:embed stdbuild.sh
	standardBuildFS        embed.FS
	standardBuildEmbedStep = &builtins.EmbedFiles{
		Name:  "stdbuild-embed",
		Files: &standardBuildFS,
	}
)

func (b *StandardBuild) Evaluate(storageDir string) (closure types.DerivationClosure, err error) {
	srcStep := &builtins.FetchURL{
		Name:          fmt.Sprintf("%s-source", b.Name),
		URL:           b.Source.URL,
		HashAlgorithm: b.Source.HashAlgorithm,
		HashString:    b.Source.HashString,
	}
	dc := Dockcross{
		Name:     b.Name,
		Platform: b.Platform,
		Command:  fmt.Sprintf("${%s}/stdbuild.sh", standardBuildEmbedStep.Name),
		Env: append(
			b.Phases.Env(),
			fmt.Sprintf("src=${%s}", srcStep.Name),
		),
		Dependencies: append([]types.BuildStep{
			srcStep,
			standardBuildEmbedStep,
		}, b.Dependencies...),
		Outputs: b.Outputs,
	}
	if closure, err = dc.Evaluate(storageDir); err != nil {
		return
	}
	d := dc.Derivation()
	b.derivation = &d
	return
}

func (b *StandardBuild) Derivation() types.Derivation {
	return *b.derivation
}
