package builtins

import (
	"context"
	"crypto"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"infra/tools/buildenv/types"
)

const EmbedFilesBuilder = BuiltinFuncPrefix + "embedfiles"

type embedFilesFS struct {
	fs   fs.FS
	root string
}

var (
	embedFilesHashMap       = make(map[string]embedFilesFS)
	embedFilesHashAlgorithm = crypto.SHA256
)

type EmbedFiles struct {
	Name    string
	Files   *embed.FS
	Root    string
	Outputs []string

	derivation *types.Derivation
}

func (ef *EmbedFiles) Evaluate(storageDir string) (types.DerivationClosure, error) {
	h := embedFilesHashAlgorithm.New()
	root := ef.Root
	if root == "" {
		root = "."
	}
	fs.WalkDir(ef.Files, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if _, err := h.Write([]byte(path)); err != nil {
			return fmt.Errorf("write path failed: %s: %w", path, err)
		}
		if d.IsDir() {
			return nil
		}
		f, err := ef.Files.Open(path)
		if err != nil {
			return fmt.Errorf("open file failed: %s: %w", path, err)
		}
		if _, err := io.Copy(h, f); err != nil {
			return fmt.Errorf("write file failed: %s: %w", path, err)
		}
		return nil
	})
	hashValue := fmt.Sprintf("%s:%x", embedFilesHashAlgorithm, h.Sum(nil))
	embedFilesHashMap[hashValue] = embedFilesFS{ef.Files, root}
	ef.derivation = &types.Derivation{
		Name:    ef.Name,
		Builder: EmbedFilesBuilder,
		Args:    []string{hashValue},
		Outputs: ef.Outputs,
	}
	return types.DerivationClosure{*ef.derivation}, nil
}

func (ef *EmbedFiles) Derivation() types.Derivation {
	return *ef.derivation
}

func embedFiles(ctx context.Context, out string, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("invalid arguments: %v", args)
	}

	h := embedFilesHashAlgorithm.New()
	files := embedFilesHashMap[args[0]]
	fs.WalkDir(files.fs, files.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if _, err := h.Write([]byte(path)); err != nil {
			return fmt.Errorf("write path failed: %s: %w", path, err)
		}

		dst := filepath.Join(out, path)
		if d.IsDir() {
			if err := os.MkdirAll(dst, os.ModePerm); err != nil {
				return fmt.Errorf("create dir failed: %s: %w", dst, err)
			}
			return nil
		}

		dstFile, err := os.Create(dst)
		if err != nil {
			return fmt.Errorf("create dst file failed: %s: %w", dst, err)
		}
		srcFile, err := files.fs.Open(path)
		if err != nil {
			return fmt.Errorf("open src file failed: %s: %w", dst, err)
		}
		if _, err := io.Copy(dstFile, io.TeeReader(srcFile, h)); err != nil {
			return fmt.Errorf("copy file failed: %s: %w", dst, err)
		}
		srcInfo, err := srcFile.Stat()
		if err != nil {
			return fmt.Errorf("get file info failed: %s: %w", path, err)
		}
		if err := dstFile.Chmod(srcInfo.Mode()); err != nil {
			return fmt.Errorf("chmod failed: %s: %w", dst, err)
		}
		return nil
	})

	hashValue := fmt.Sprintf("%s:%x", embedFilesHashAlgorithm, h.Sum(nil))
	if hashValue != args[0] {
		return fmt.Errorf("hash value mismach: expected: %s, result: %s", args[0], hashValue)
	}
	return nil
}
