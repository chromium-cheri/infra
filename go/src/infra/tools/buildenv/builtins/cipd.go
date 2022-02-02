package builtins

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"infra/tools/buildenv/types"

	"go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/cipd/common"
)

const CIPDEnsureBuilder = BuiltinFuncPrefix + "cipdEnsure"

type CIPDEnsure struct {
	Name       string
	Packages   common.PinSliceBySubdir
	ServiceURL string
	Outputs    []string

	derivation *types.Derivation `json:"-"`
}

func (c *CIPDEnsure) Evaluate(storageDir string) (types.DerivationClosure, error) {
	arg, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("encode json failed: %v: %w", arg, err)
	}
	c.derivation = &types.Derivation{
		Name:    c.Name,
		Builder: CIPDEnsureBuilder,
		Args:    []string{string(arg)},
		Outputs: c.Outputs,
	}
	return types.DerivationClosure{*c.derivation}, nil
}

func (c *CIPDEnsure) Derivation() types.Derivation {
	return *c.derivation
}

func cipdEnsure(ctx context.Context, l *log.Logger, out string, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid arguments: %v", args)
	}
	var arg CIPDEnsure
	if err := json.Unmarshal([]byte(args[0]), &arg); err != nil {
		return fmt.Errorf("parse argument failed: %s: %w", args[0], err)
	}

	opts := cipd.ClientOptions{
		Root:       out,
		ServiceURL: arg.ServiceURL,
		UserAgent:  fmt.Sprintf("buildenv, %s", cipd.UserAgent),
	}
	clt, err := cipd.NewClient(opts)
	if err != nil {
		return fmt.Errorf("create cipd client failed: %w", err)
	}

	actionMap, err := clt.EnsurePackages(ctx, arg.Packages, nil)
	if err != nil {
		return fmt.Errorf("failed to install CIPD packages: %w", err)
	}
	if len(actionMap) > 0 {
		errorCount := 0
		for root, action := range actionMap {
			errorCount += len(action.Errors)
			for _, err := range action.Errors {
				l.Printf("CIPD root %q action %q for pin %q encountered error: %s", root, err.Action, err.Pin, err)
			}
		}
		if errorCount > 0 {
			return fmt.Errorf("CIPD package installation encountered %d error(s)", errorCount)
		}
	}
	return nil
}
