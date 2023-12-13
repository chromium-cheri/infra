package execution

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEvalSymlinks(t *testing.T) {
	baseDir, err := os.MkdirTemp("", "kajiya-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer func() {
		// Ignore errors here, as we can't do much about them.
		_ = os.RemoveAll(baseDir)
	}()

	// We will create the following directory structure:
	// baseDir/a/hello.h
	// baseDir/b/hdrs -> ../a
	// baseDir/b/hello.c
	// baseDir/c/src -> ../b
	// baseDir/c/readme.txt

	// Create the directories
	for _, dir := range []string{"a", "b", "c"} {
		if err = os.Mkdir(filepath.Join(baseDir, dir), 0755); err != nil {
			t.Fatalf("failed to create directory %s: %v", dir, err)
		}
	}

	// Create the files
	for _, file := range []string{"a/hello.h", "b/hello.c", "c/readme.txt"} {
		f, err := os.Create(filepath.Join(baseDir, file))
		if err != nil {
			t.Fatalf("failed to create file %s: %v", file, err)
		}
		if err = f.Close(); err != nil {
			t.Fatalf("failed to close file %s: %v", file, err)
		}
	}

	// Create the symlinks
	if err = os.Symlink("../a", filepath.Join(baseDir, "b", "hdrs")); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}
	if err = os.Symlink("../b", filepath.Join(baseDir, "c", "src")); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}

	tests := []struct {
		name        string
		path        string
		parent      string
		expected    string
		expectError bool
	}{
		{name: "existing path", path: filepath.Join(baseDir, "c/src/hdrs/hello.h"), parent: baseDir, expected: "a/hello.h", expectError: false},
		{name: "non-existing path", path: filepath.Join(baseDir, "c/src/out/Default/hello.o"), parent: baseDir, expected: "b/out/Default/hello.o", expectError: false},
		{name: "non-absolute path", path: "c/readme.txt", parent: baseDir, expected: "", expectError: true},
		{name: "path outside parent", path: filepath.Join(baseDir, "../../etc/passwd"), parent: baseDir, expected: "", expectError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := evalSymlinks(tt.path, tt.parent)
			if (err != nil) != tt.expectError {
				t.Errorf("evalSymlinks() error = %v, expectError %v", err, tt.expectError)
				return
			}
			if out != tt.expected {
				t.Errorf("evalSymlinks() = %v, want %v", out, tt.expected)
			}
		})
	}
}
