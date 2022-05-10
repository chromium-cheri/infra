package wheels

import (
	"context"
	"crypto"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"

	"go.chromium.org/luci/cipd/client/cipd/ensure"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"go.chromium.org/luci/vpython/api/vpython"
	"go.chromium.org/luci/vpython/wheel"
	"google.golang.org/protobuf/proto"
)

func FromSpec(spec *vpython.Spec) (cipkg.Generator, error) {
	// Translates the packages named in spec into a CIPD ensure file.
	pslice := make(ensure.PackageSlice, len(spec.Wheel))
	for i, pkg := range spec.Wheel {
		pslice[i] = ensure.PackageDef{
			PackageTemplate:   pkg.Name,
			UnresolvedVersion: pkg.Version,
		}
	}

	wheelFiles := &builtins.CIPDEnsure{
		Name: "wheel_files",
		Ensure: ensure.File{
			ServiceURL:       chromeinfra.CIPDServiceURL,
			PackagesBySubdir: map[string]ensure.PackageSlice{"": pslice},
		},
	}

	// Use the hash of the spec to detect spec change
	b, err := proto.Marshal(spec)
	if err != nil {
		return nil, errors.Annotate(err, "failed to encode proto").Err()
	}
	sha256 := crypto.SHA256.New()
	if _, err := sha256.Write(b); err != nil {
		return nil, errors.Annotate(err, "failed to hash proto").Err()
	}
	h := hex.EncodeToString(sha256.Sum(nil))

	return &utilities.BaseGenerator{
		Name:    "wheels",
		Builder: "builtin:udf:generateWheelsDir",
		Args:    []string{"v1", h, "{{.wheel_files}}"},
		Dependencies: []cipkg.Dependency{
			{Type: cipkg.DepsHostTarget, Generator: wheelFiles},
		},
	}, nil
}

func init() {
	builtins.RegisterUserDefinedFunction("generateWheelsDir", generateWheelsDir)
}

func generateWheelsDir(ctx context.Context, cmd *exec.Cmd) error {
	// cmd.Args = ["builtin:udf:generateWheelsDir", Version, Spec, {{.wheel_files}}]
	files := cmd.Args[3]
	out := builtins.GetEnv("out", cmd.Env)
	ws, err := wheel.ScanDir(files)
	if err != nil {
		return errors.Annotate(err, "failed to scan wheels").Err()
	}
	if err := wheel.WriteRequirementsFile(filepath.Join(out, "requirements.txt"), ws); err != nil {
		return errors.Annotate(err, "failed to write requirements.txt").Err()
	}
	if err := os.Symlink(files, filepath.Join(out, "wheels")); err != nil {
		return errors.Annotate(err, "failed to symlink wheels").Err()
	}
	return nil
}
