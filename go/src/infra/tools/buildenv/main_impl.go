package buildenv

import (
	"context"
	"flag"
	"fmt"
	"infra/tools/buildenv/builder"
	"infra/tools/buildenv/types"
	"os"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/system/filesystem"
)

type rootDir string

func (r rootDir) Storage() string {
	return filepath.Join(string(r), "buildenv/store")
}

func (r rootDir) Temp() string {
	return filepath.Join(string(r), "buildenv/temp")
}

type Flags struct {
	RootDir rootDir

	flags flag.FlagSet
}

func (b *Flags) Parse(args []string) error {
	if err := b.flags.Parse(args); err != nil {
		return err
	}

	if b.flags.NArg() != 1 {
		return fmt.Errorf("invalid args")
	}
	absRootDir, err := filepath.Abs(string(b.flags.Arg(0)))
	if err != nil {
		return fmt.Errorf("abs dir failed: %s: %w", b.flags.Arg(0), err)
	}
	b.RootDir = rootDir(absRootDir)
	return nil
}

func MainImpl(ctx context.Context, flags *Flags, target types.BuildStep) error {
	if err := flags.Parse(os.Args[1:]); err != nil {
		return fmt.Errorf("parse command line args failed: %w", err)
	}

	for _, dir := range []string{flags.RootDir.Storage(), flags.RootDir.Temp()} {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return fmt.Errorf("create %s failed: %w", dir, err)
		}
	}

	// Remove imcomplete build result
	{
		ds, err := os.ReadDir(flags.RootDir.Storage())
		if err != nil {
			return fmt.Errorf("read storage dir failed: %w", err)
		}
		drvs := make(map[string]struct{})
		for _, d := range ds {
			if d.IsDir() {
				continue
			}
			drvs[strings.TrimSuffix(d.Name(), ".drv")] = struct{}{}
		}

		for _, d := range ds {
			if !d.IsDir() {
				continue
			}
			if _, ok := drvs[d.Name()]; ok {
				continue
			}
			filesystem.RemoveAll(filepath.Join(flags.RootDir.Storage(), d.Name()))
		}
	}

	// Evaluate target derivation
	closure, err := target.Evaluate(flags.RootDir.Storage())
	if err != nil {
		return fmt.Errorf("evaluate derivations failed: %w", err)
	}

	// Prevent accessing environment variables during build
	os.Clearenv()

	b := builder.Builder{
		StorageDir: flags.RootDir.Storage(),
		TempDir:    flags.RootDir.Temp(),
	}

	if err := b.BuildClosure(ctx, closure); err != nil {
		return fmt.Errorf("execute build step failed: %w", err)
	}
	return nil
}
