package main

import (
	"context"
	"log"
	"os"

	"infra/tools/vpython_ng/pkg/application"
	"infra/tools/vpython_ng/pkg/python"
	"infra/tools/vpython_ng/pkg/wheels"
)

func main() {
	ctx := context.Background()

	app := application.Application{}

	if err := app.ParseEnvs(ctx); err != nil {
		log.Fatalf("failed to parse env: %v", err)
	}

	if err := app.ParseArgs(ctx, os.Args[1:]); err != nil {
		log.Fatalf("failed to parse args: %v", err)
	}

	if app.Bypass {
		if err := app.ExecutePython(ctx); err != nil {
			log.Fatalf("failed to execute python directly: %v", err)
		}
		return
	}

	spec, err := app.LoadSpec(ctx)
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

	if err := app.BuildVENV(ctx, venv); err != nil {
		log.Fatalf("failed to build venv: %v", err)
	}

	if err := app.ExecutePython(ctx); err != nil {
		log.Fatalf("failed to execute python: %v", err)
	}
}
