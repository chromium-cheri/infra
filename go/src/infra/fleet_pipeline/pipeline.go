package main

import (
	"context"
	"fmt"

	"go.chromium.org/infra/fleet_pipeline/config"
	"go.chromium.org/infra/fleet_pipeline/internal/driver"
	"go.chromium.org/infra/fleet_pipeline/internal/fetcher"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

func createPipeline(ctx context.Context, cfg *config.Pipeline, devDrivers bool) error {
	fetcherObj, err := createFetcher(cfg.GetName(), cfg.GetDefinition().GetFrom())
	if err != nil {
		return fmt.Errorf("exec pipeline: %w", err)
	}
	if fetcherObj == nil {
		return fmt.Errorf("exec pipeline: empty fetcher")
	}

	table, err := fetcherObj.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("exec pipeline: %w", err)
	}

	t2, err := processTransformers(ctx, cfg.GetName(), cfg.Definition.GetTransformers(), table)
	if err != nil {
		return fmt.Errorf("exec pipeline: %w", err)
	}
	if err := processDrivers(ctx, cfg.GetName(), cfg.GetDefinition().GetDrivers(), devDrivers, t2); err != nil {
		return fmt.Errorf("exec pipeline: %w", err)
	}
	// processForks(ctx)
	//
	return nil
}

func createFetcher(name string, source *config.DataSource) (fetcher.Fetcher, error) {
	if f := source.GetFile(); f != nil {
		if f.GetPath() != "" {
			return fetcher.NewFileFetcherFromPath(f.GetPath())
		}
		if c := f.GetContent(); c != "" {
			return fetcher.NewFileFetcherFromContent(c), nil
		}
	}
	if s := source.GetBigQuery(); s != nil {
		return fetcher.NewBigquery(s.GetProjectId(), s.GetQuery()), nil
	}
	if s := source.GetSwarming(); s != nil {
		return fetcher.NewSwarming(s.GetServer(), source.GetWhere().GetSimple(), source.GetSelect(), nil), nil
	}

	return nil, fmt.Errorf("Error creating fetcher for pipeline: %s, unknown source type: %v", name, source)
}

func processDrivers(ctx context.Context, name string, drivers []*config.Destination, devDrivers bool, table *pipelinedata.Table) error {
	for _, driver := range drivers {
		driverObj, err := createDriver(ctx, name, driver, devDrivers)
		if err != nil {
			return fmt.Errorf("processDrivers: %w", err)
		}

		if err := driverObj.Drive(ctx, table); err != nil { // Pass context and table to driver
			return fmt.Errorf("Error during drive for pipeline: %s, error: %w", name, err)
		}
	}
	return nil
}

func createDriver(ctx context.Context, name string, dest *config.Destination, devDrivers bool) (driver.Driver, error) {
	if d := dest.GetUfs(); d != nil {
		return driver.NewUFS(ctx, devDrivers || d.GetInstance().GetDev(), d.GetInstance().GetNamespace(), d.GetUfsResource(), d.GetResourceKey(), d.GetAttributeMap())
	}
	return nil, fmt.Errorf("create driver: unknown driver type")
}
