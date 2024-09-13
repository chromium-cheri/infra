package isolate

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"infra/build/siso/hashfs"
	"infra/build/siso/reapi/reapitest"
)

func setupFiles(t *testing.T, dir, name string) {
	t.Helper()
	root := filepath.Join("testdata", name)
	err := filepath.Walk(root, func(pathname string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, pathname)
		if err != nil {
			return err
		}
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(dir, name), 0755)
		}
		if info.Mode()&fs.ModeSymlink == fs.ModeSymlink {
			target, err := os.Readlink(pathname)
			if err != nil {
				return err
			}
			return os.Symlink(target, filepath.Join(dir, name))
		}
		buf, err := os.ReadFile(pathname)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, name), buf, info.Mode())
	})
	if err != nil {
		t.Fatal(err)
	}
}

func setupBuildDir(ctx context.Context, t *testing.T, dir string) (string, *hashfs.HashFS, func()) {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	buildDir := filepath.Join(dir, "out/siso")
	err = os.MkdirAll(buildDir, 0755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.Chdir(buildDir)
	if err != nil {
		t.Fatal(err)
	}
	hfs, err := hashfs.New(ctx, hashfs.Option{})
	if err != nil {
		t.Fatal(err)
	}
	return buildDir, hfs, func() {
		err := os.Chdir(wd)
		if err != nil {
			t.Fatal(err)
		}
		err = hfs.Close(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestUpload(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	setupFiles(t, dir, t.Name())
	buildDir, hfs, cleanup := setupBuildDir(ctx, t, dir)
	defer cleanup()

	cl := reapitest.New(ctx, t, &reapitest.Fake{})

	target := "base_unittests"
	_, err := upload(ctx, dir, buildDir, hfs, cl, target)
	if err != nil {
		t.Errorf("failed to upload. %v", err)
	}
}
