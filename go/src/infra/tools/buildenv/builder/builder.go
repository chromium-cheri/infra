package builder

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"infra/tools/buildenv/builtins"
	"infra/tools/buildenv/types"

	"go.chromium.org/luci/common/system/filesystem"
)

type Builder struct {
	TempDir    string
	StorageDir string
}

func (b *Builder) BuildClosure(ctx context.Context, drvs types.DerivationClosure) error {
	for _, drv := range drvs {
		log.Printf("Building %s ...", drv.ID())
		if err := b.BuildDerivation(ctx, drv); err != nil {
			return fmt.Errorf("build %s faile: %w", drv.Name, err)
		}
	}
	return nil
}

func (b *Builder) BuildDerivation(ctx context.Context, drv types.Derivation) error {
	id := drv.ID()

	// Check if derivation has been cached
	if _, err := os.Stat(id.MetaPath(b.StorageDir)); err == nil {
		return nil
	}

	outputDir := id.DataPath(b.StorageDir)
	if err := filesystem.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("remove storage dir failed %s: %w", outputDir, err)
	}

	// Prepare build environment
	tdir, err := os.MkdirTemp(b.TempDir, drv.Name)
	if err != nil {
		return fmt.Errorf("create temp dir failed: %s: %w", drv.Name, err)
	}
	buildDir := filepath.Join(tdir, "build")
	for _, dir := range []string{buildDir, outputDir} {
		if err := os.Mkdir(dir, os.ModePerm); err != nil {
			return fmt.Errorf("create dir failed: %s: %w", dir, err)
		}
	}

	// Create log file
	buildLog := filepath.Join(tdir, "build.log")
	logf, err := os.Create(buildLog)
	if err != nil {
		return fmt.Errorf("create log file failed: %w", err)
	}

	// Run derivation builder
	if err := func() error {
		if builtins.IsBuiltinFunc(drv.Builder) {
			if err := builtins.Run(ctx, logf, outputDir, drv); err != nil {
				return fmt.Errorf("run builtin func failed: %w", err)
			}
		} else {
			cmd := exec.CommandContext(ctx, drv.Builder, drv.Args...)
			cmd.Stdout = logf
			cmd.Stderr = logf
			cmd.Env = append([]string{fmt.Sprintf("out=%s", outputDir)}, drv.Env...)
			cmd.Dir = buildDir
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("run command failed: %w", err)
			}
		}
		return nil
	}(); err != nil {
		log.Printf("build error log: %s", buildLog)
		return err
	}

	// Save derivation meta
	meta, err := os.Create(id.MetaPath(b.StorageDir))
	if err != nil {
		return fmt.Errorf("create metadata file failed: %s: %w", drv.Name, err)
	}
	defer meta.Close()
	if err := json.NewEncoder(meta).Encode(drv); err != nil {
		return fmt.Errorf("save metadata failed: %s: %w", drv.Name, err)
	}

	return nil
}
