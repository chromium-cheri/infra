package builtins

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"infra/libs/cipkg"

	"go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/cipd/client/cipd/ensure"
	"go.chromium.org/luci/cipd/client/cipd/template"
)

// CIPDEnsure is used for downloading CIPD packages. It behaves similar to
// `cipd ensure` for the provided ensure file and use ${out} as the cipd
// root path.
const CIPDEnsureBuilder = BuiltinBuilderPrefix + "cipdEnsure"

type CIPDEnsure struct {
	Name     string
	Ensure   ensure.File
	Expander []string
}

func (c *CIPDEnsure) Generate(ctx *cipkg.BuildContext) (cipkg.Derivation, error) {
	var w strings.Builder
	if err := c.Ensure.Serialize(&w); err != nil {
		return cipkg.Derivation{}, fmt.Errorf("failed to encode ensure file: %v: %w", c.Ensure, err)
	}
	return cipkg.Derivation{
		Name:    c.Name,
		Builder: CIPDEnsureBuilder,
		Args:    []string{"-ensure", w.String()},
		Env:     c.Expander,
	}, nil
}

func cipdEnsure(ctx context.Context, cmd *exec.Cmd) error {
	// cmd.Args = ["builtin:cipdEnsure", "-ensure", Ensure{...}]
	if len(cmd.Args) != 3 {
		return fmt.Errorf("invalid arguments: %v", cmd.Args)
	}
	var ensureFile io.Reader
	switch cmd.Args[1] {
	case "-ensure":
		ensureFile = strings.NewReader(cmd.Args[2])
	case "-ensure-file":
		// This is not the recommended way to use the builtin cipd client. In most
		// cases user should either include the ensure file into the code or use
		// the commandline tool.
		// Also because it requires another derivation as input to provide the
		// ensure file, there won't be a trivial Generator. Users need to figure
		// out how to generate the derivation properly themselves.
		// This exists because sometimes the ensure file is generated dynamicly and
		// the commandline tool for cipd may not be available (e.g. vpython).
		var err error
		f, err := os.Open(cmd.Args[2])
		if err != nil {
			return fmt.Errorf("open ensure file failed: %s: %w", cmd.Args[2], err)
		}
		defer f.Close()
		ensureFile = f
	default:
		return fmt.Errorf("invalid arguments: %v", cmd.Args)
	}
	out := GetEnv("out", cmd.Env)

	ef, err := ensure.ParseFile(ensureFile)
	if err != nil {
		return fmt.Errorf("failed to parse argument: %s: %w", cmd.Args[1], err)
	}

	opts := cipd.ClientOptions{
		Root:       out,
		ServiceURL: ef.ServiceURL,
		UserAgent:  fmt.Sprintf("cipkg, %s", cipd.UserAgent),
	}
	clt, err := cipd.NewClient(opts)
	if err != nil {
		return fmt.Errorf("failed to create cipd client: %w", err)
	}

	expander := template.DefaultExpander()
	for _, env := range cmd.Env {
		e := strings.SplitN(env, "=", 2)
		expander[e[0]] = e[1]
	}
	resolver := cipd.Resolver{Client: clt}
	resolved, err := resolver.Resolve(ctx, ef, expander)
	if err != nil {
		return fmt.Errorf("failed to resolve CIPD package: %w", err)
	}

	actionMap, err := clt.EnsurePackages(ctx, resolved.PackagesBySubdir, nil)
	if err != nil {
		return fmt.Errorf("failed to install CIPD packages: %w", err)
	}
	if len(actionMap) > 0 {
		errorCount := 0
		for root, action := range actionMap {
			errorCount += len(action.Errors)
			for _, err := range action.Errors {
				fmt.Fprintf(cmd.Stderr, "cipd root %q action %q for pin %q encountered error: %s", root, err.Action, err.Pin, err)
			}
		}
		if errorCount > 0 {
			return fmt.Errorf("cipd packages installation encountered %d error(s)", errorCount)
		}
	}
	return nil
}
