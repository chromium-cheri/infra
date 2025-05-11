package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"go.chromium.org/infra/fleet_pipeline/config"
	"google.golang.org/protobuf/encoding/protojson"
)

func loadConfigsAndUpdateSchedulers(ctx context.Context, configDir string, schedulerConfig *SchedulerConfig) error {
	cfgs, err := loadAllConfigs(ctx, configDir)
	if err != nil {
		return fmt.Errorf("load configs and update scheduler: %w", err)
	}
	client, err := newSchedulerClient(ctx)
	if err != nil {
		return fmt.Errorf("load configs and update scheduler: %w", err)
	}
	if err := manageSchedulerJobs(ctx, client, schedulerConfig, cfgs); err != nil {
		return fmt.Errorf("load configs and update scheduler: %w", err)
	}
	return nil
}

// loadAllConfigs processes all .cfg files in the given directory
func loadAllConfigs(ctx context.Context, configDir string) ([]*config.Pipeline, error) {
	result := []*config.Pipeline{}
	err := filepath.Walk(configDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return fmt.Errorf("loadAllConfigs: %w", err)
		}

		if !info.IsDir() && filepath.Ext(path) == ".cfg" {
			cfg, err := processConfigFile(ctx, path)
			if err != nil {
				return fmt.Errorf("loadAllConfigs: %w", err)
			}
			result = append(result, cfg)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("loadAllConfigs: %w", err)
	}
	return result, nil
}

// processConfigFile reads and processes a single .cfg file.
func processConfigFile(ctx context.Context, path string) (*config.Pipeline, error) {
	fileData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("processConfigFile: error reading file %s: %w", path, err)
	}

	pipeline := &config.Pipeline{}
	err = protojson.Unmarshal(fileData, pipeline)
	if err != nil {
		return nil, fmt.Errorf("processConfigFile: error unmarshalling JSON from %s: %w", path, err)
	}
	return pipeline, nil
}
