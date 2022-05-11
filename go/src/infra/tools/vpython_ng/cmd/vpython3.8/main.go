package main

import (
	"os"
	"time"

	"infra/tools/vpython_ng/pkg/application"
	"infra/tools/vpython_ng/pkg/python"
	"infra/tools/vpython_ng/pkg/wheels"
)

// TODO:
// - Expand vpython_platform
// - Add tests
// - pep425tags?
func main() {
	app := application.Application{
		PruneThreshold:    7 * 24 * time.Hour, // One week.
		MaxPrunesPerSweep: 3,
	}
	app.Initialize()

	if err := app.ParseEnvs(); err != nil {
		app.Fatalf("failed to parse env: %v", err)
	}

	if err := app.ParseArgs(os.Args[1:]); err != nil {
		app.Fatalf("failed to parse args: %v", err)
	}

	if app.Bypass {
		if err := app.ExecutePython(); err != nil {
			app.Fatalf("failed to execute python directly: %v", err)
		}
		return
	}

	spec, err := app.LoadSpec()
	if err != nil {
		app.Fatalf("failed to load spec: %v", err)
	}

	env := python.NewEnvironment(python.Versions{
		CPython:    "version:2@3.8.10.chromium.24",
		VirtualENV: "version:2@16.7.10.chromium.7",
	})
	wheels, err := wheels.FromSpec(spec, env.Pep425Tags())
	if err != nil {
		app.Fatalf("failed to parse spec: %v", err)
	}
	venv := env.WithWheels(wheels)

	if err := app.BuildVENV(venv); err != nil {
		app.Fatalf("failed to build venv: %v", err)
	}

	if err := app.ExecutePython(); err != nil {
		app.Fatalf("failed to execute python: %v", err)
	}
}
