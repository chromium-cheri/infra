package main

import (
	"os"
	"path/filepath"
	"testing"

	"infra/tools/vpython_ng/pkg/application"
	"infra/tools/vpython_ng/pkg/python"
	"infra/tools/vpython_ng/pkg/wheels"

	"go.chromium.org/luci/common/system/exitcode"
	"go.chromium.org/luci/common/system/filesystem"
)

var testStorageDir string

func testData(filename string) string {
	return filepath.Join("..", "..", "testdata", filename)
}

func run(args []string, app *application.Application) error {
	app.ForkExec = true // Prevent using execve

	app.Initialize()

	app.Must(app.ParseArgs(append([]string{"-vpython-root", testStorageDir}, args...)))

	app.Must(app.LoadSpec())
	app.Must(func() error {
		env := python.NewEnvironment(python.Versions{
			CPython:    "version:2@3.8.10.chromium.24",
			VirtualENV: "version:2@16.7.10.chromium.7",
		})
		wheels, err := wheels.FromSpec(app.VpythonSpec, env.Pep425Tags())
		if err != nil {
			return err
		}
		venv := env.WithWheels(wheels)
		return app.BuildVENV(venv)
	}())
	return app.ExecutePython()
}

func init() {

}

func TestMain(m *testing.M) {
	var err error

	if testStorageDir, err = os.MkdirTemp("", "vpython-test-"); err != nil {
		panic(err)
	}

	rc := m.Run()

	if err = filesystem.RemoveAll(testStorageDir); err != nil {
		panic(err)
	}

	os.Exit(rc)
}

func TestExitCode(t *testing.T) {
	err := run([]string{
		"-vpython-spec",
		testData("default.vpython3"),
		testData("test_exit_code.py"),
	}, &application.Application{})

	if rc, has := exitcode.Get(err); !has || rc != 42 {
		t.Errorf("expect error with code 42, got %v", err)
	}
}
