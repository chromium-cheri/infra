package builtins

import (
	"bytes"
	"context"
	"crypto"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"

	"infra/tools/buildenv/types"
)

const FetchURLBuilder = BuiltinFuncPrefix + "fetchurl"

type FetchURL struct {
	Name          string
	URL           string
	Filename      string
	Executable    bool
	HashAlgorithm crypto.Hash
	HashString    string

	derivation *types.Derivation `json:"-"`
}

func (f *FetchURL) Evaluate(storageDir string) (types.DerivationClosure, error) {
	arg, err := json.Marshal(f)
	if err != nil {
		return nil, fmt.Errorf("encode json failed: %v: %w", arg, err)
	}
	f.derivation = &types.Derivation{
		Name:    f.Name,
		Builder: FetchURLBuilder,
		Args:    []string{string(arg)},
	}
	return types.DerivationClosure{*f.derivation}, nil
}

func (f *FetchURL) Derivation() types.Derivation {
	return *f.derivation
}

func fetchURL(ctx context.Context, out string, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid arguments: %v", args)
	}
	var arg FetchURL
	if err := json.Unmarshal([]byte(args[0]), &arg); err != nil {
		return fmt.Errorf("parse argument failed: %s: %w", args[0], err)
	}
	if !arg.HashAlgorithm.Available() {
		return fmt.Errorf("unavailable hash algorithm: %s", arg.HashAlgorithm)
	}
	h := arg.HashAlgorithm.New()
	hv, err := hex.DecodeString(arg.HashString)
	if err != nil {
		return fmt.Errorf("decode hash string failed: %s: %w", arg.HashString, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, arg.URL, nil)
	if err != nil {
		return fmt.Errorf("new request failed: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("get url failed: %w", err)
	}
	defer resp.Body.Close()

	if arg.Filename == "" {
		arg.Filename = path.Base(resp.Request.URL.Path)
	}
	filename := filepath.Join(out, arg.Filename)
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create file failed: %s: %w", filename, err)
	}
	defer f.Close()

	r := io.TeeReader(resp.Body, h)
	if _, err := io.Copy(f, r); err != nil {
		return fmt.Errorf("download file failed: %s: %w", filename, err)
	}
	hresp := h.Sum(nil)
	if !bytes.Equal(hv, hresp) {
		return fmt.Errorf("hash value mismatch: expected: %x, result: %x", hv, hresp)
	}

	if arg.Executable {
		finfo, err := f.Stat()
		if err != nil {
			return fmt.Errorf("get file info failed: %s: %w", filename, err)
		}
		if err := os.Chmod(filename, finfo.Mode()|0100); err != nil {
			return fmt.Errorf("chmod file failed: %s: %w", filename, err)
		}
	}
	return nil
}
