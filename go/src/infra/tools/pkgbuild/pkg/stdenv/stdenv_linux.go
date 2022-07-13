package stdenv

import (
	"fmt"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"
)

func (g *Generator) getSource() (cipkg.Generator, error) {
	switch s := g.Source.(type) {
	case SourceGit:
		panic("unimplemented")
	case SourceURL:
		return &builtins.FetchURL{
			Name:          fmt.Sprintf("%s_source", g.Name),
			URL:           s.URL,
			HashAlgorithm: s.HashAlgorithm,
			HashString:    s.HashString,
		}, nil
	default:
		return nil, fmt.Errorf("unknown source type %#v:", s)
	}
}

//const setupScript = `
//_executeCmd() {
//	docker run --rm \
//		-v "$out:$out" \
//	  -v "$(pwd):$(pwd)" \
//		--workdir "$(pwd)" \
//		--user "$(id -u):$(id -g)" \
//		gcr.io/chromium-container-registry/infra-dockerbuild/manylinux-x64-py3:v1.4.17 "$@"
//}
//
//# Set SHELL to the path inside the container
//export SHELL=/usr/bin/bash
//
//source {{.stdenv}}/setup.sh
//`

const preHook = `
def execute_cmd(exe):
  ctx = exe.current_context
  cwd = os.getcwd()
  out = exe.env["out"]

  docker = ['docker', 'run', '--rm',
      '--volume', f'{out}:{out}',
      '--volume', f'{cwd}:{cwd}',
      '--workdir', cwd,
      '--user', f'{os.getuid()}:{os.getgid()}',
      'gcr.io/chromium-container-registry/infra-dockerbuild/manylinux-x64-py3:v1.4.17',
  ]
  subprocess.check_call(docker + ctx.args, env=exe.env)
  return True

exe.add_hook('executeCmd', execute_cmd)
`

func (g *Generator) Generate(ctx *cipkg.BuildContext) (cipkg.Derivation, cipkg.PackageMetadata, error) {
	src, err := g.getSource()
	if err != nil {
		return cipkg.Derivation{}, cipkg.PackageMetadata{}, err
	}

	base := &utilities.BaseGenerator{
		Name:    g.Name,
		Builder: "{{.stdenv_python3}}/bin/python3",
		Args:    []string{"-I", "-B", "-c", setupScript},
		Env: append([]string{
			fmt.Sprintf("preHook=%s", preHook),
			"buildFlags=",
			"installFlags=",
			fmt.Sprintf("srcs={{.%s_source}}", g.Name),
		}, g.Env...),
		Dependencies: []utilities.BaseDependency{
			{Type: cipkg.DepsBuildHost, Generator: src},
			{Type: cipkg.DepsBuildHost, Generator: common.Stdenv},
			{Type: cipkg.DepsBuildHost, Generator: common.PosixUtils},
			{Type: cipkg.DepsBuildHost, Generator: common.Docker},
			{Type: cipkg.DepsBuildHost, Generator: common.Git},
			{Type: cipkg.DepsBuildHost, Generator: common.Python3},
		},
	}
	return base.Generate(ctx)
}
