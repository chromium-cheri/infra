package main

import (
	"log"
	"os"
	"time"

	"infra/tools/vpython_ng/pkg/application"
	"infra/tools/vpython_ng/pkg/python"
	"infra/tools/vpython_ng/pkg/wheels"
)

// TODO:
// 1. Pruning
// 2. Logging
// 3. Expand vpython_platform
// 4. Add tests
// 5. pep425tags?
func main() {
	app := application.Application{
		PruneThreshold:    7 * 24 * time.Hour, // One week.
		MaxPrunesPerSweep: 3,
	}

	if err := app.ParseEnvs(); err != nil {
		log.Fatalf("failed to parse env: %v", err)
	}

	if err := app.ParseArgs(os.Args[1:]); err != nil {
		log.Fatalf("failed to parse args: %v", err)
	}

	if app.Bypass {
		if err := app.ExecutePython(); err != nil {
			log.Fatalf("failed to execute python directly: %v", err)
		}
		return
	}

	spec, err := app.LoadSpec()
	if err != nil {
		log.Fatalf("failed to load spec: %v", err)
	}

	wheels, err := wheels.FromSpec(spec)
	if err != nil {
		log.Fatalf("failed to parse spec: %v", err)
	}

	venv := python.WithWheels(
		python.Versions{
			CPython:    "version:2@3.8.10.chromium.24",
			VirtualENV: "version:2@16.7.10.chromium.7",
		},
		wheels,
	)

	if err := app.BuildVENV(venv); err != nil {
		log.Fatalf("failed to build venv: %v", err)
	}

	if err := app.ExecutePython(); err != nil {
		log.Fatalf("failed to execute python: %v", err)
	}
}
