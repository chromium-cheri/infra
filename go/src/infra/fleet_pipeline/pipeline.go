package main

import (
	"context"
	"fmt"

	"go.chromium.org/infra/fleet_pipeline/config"
	"go.chromium.org/infra/fleet_pipeline/internal/driver"
	"go.chromium.org/infra/fleet_pipeline/internal/fetcher"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

func createPipeline(ctx context.Context, cfg *config.Pipeline, devDrivers bool) (map[string]string, error) {
	fetcherObj, err := createFetcher(ctx, cfg.GetName(), cfg.GetDefinition().GetFrom())
	if err != nil {
		return nil, fmt.Errorf("exec pipeline: %w", err)
	}
	if fetcherObj == nil {
		return nil, fmt.Errorf("exec pipeline: empty fetcher")
	}

	table, err := fetcherObj.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("exec pipeline: %w", err)
	}

	t2, err := processTransformers(ctx, cfg.GetName(), cfg.Definition.GetTransformers(), table)
	if err != nil {
		return nil, fmt.Errorf("exec pipeline: %w", err)
	}
	payload, err := processDrivers(ctx, cfg.GetName(), cfg.GetDefinition().GetDrivers(), devDrivers, t2)
	if err != nil {
		return nil, fmt.Errorf("exec pipeline: %w", err)
	}
	// processForks(ctx)
	//
	return payload, nil
}

func createFetcher(ctx context.Context, name string, source *config.DataSource) (fetcher.Fetcher, error) {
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

	if s := source.GetUfs(); s != nil {
		inst := s.GetInstance()
		return fetcher.NewUFS(ctx, inst.GetDev(), inst.GetNamespace(), s.GetUfsResource(), s.GetFields())
	}
	return nil, fmt.Errorf("Error creating fetcher for pipeline: %s, unknown source type: %v", name, source)
}

func processDrivers(ctx context.Context, name string, drivers []*config.Destination, devDrivers bool, table *pipelinedata.Table) (map[string]string, error) {
	result := map[string]string{}
	for _, driver := range drivers {
		driverObj, err := createDriver(ctx, name, driver, devDrivers)
		if err != nil {
			return nil, fmt.Errorf("processDrivers: %w", err)
		}

		payload, err := driverObj.Drive(ctx, table)
		if err != nil { // Pass context and table to driver
			return nil, fmt.Errorf("Error during drive for pipeline: %s, error: %w", name, err)
		}
		result[name] = payload
	}
	return result, nil
}

func createDriver(ctx context.Context, name string, dest *config.Destination, devDrivers bool) (driver.Driver, error) {
	if d := dest.GetUfs(); d != nil {
		return driver.NewUFS(ctx, devDrivers || d.GetInstance().GetDev(), d.GetInstance().GetNamespace(), d.GetUfsResource(), d.GetResourceKey(), d.GetAttributeMap())
	}
	if d := dest.GetFile(); d != nil {
		return driver.NewFile(d.GetPath(), d.GetTemplate()), nil
	}
	return nil, fmt.Errorf("create driver: unknown driver type")
}
