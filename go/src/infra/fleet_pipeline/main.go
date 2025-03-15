package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/infra/fleet_pipeline/config"
	"go.chromium.org/infra/fleet_pipeline/internal/driver"
	"go.chromium.org/infra/fleet_pipeline/internal/fetcher"
	"go.chromium.org/infra/fleet_pipeline/internal/pipelinedata"
)

func main() {
	configDir := flag.String("config-dir", ".", "Directory containing .cfg files")
	flag.Parse()

	ctx := context.Background()
	processConfigs(ctx, *configDir)
}

func processConfigs(ctx context.Context, configDir string) {
	files, err := os.ReadDir(configDir)
	if err != nil {
		log.Fatalf("Error reading directory: %v", err)
	}

	var wg sync.WaitGroup

	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".cfg" {
			filePath := filepath.Join(configDir, file.Name())
			cfg := loadConfigFile(filePath)
			if cfg != nil {
				wg.Add(1)
				go func() {
					defer wg.Done()
					createPipeline(ctx, cfg)
				}()
			}
		}
	}

	wg.Wait()
	fmt.Println("All configurations processed.")
}

func loadConfigFile(filePath string) *config.Pipeline {
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Printf("Error reading config file %s: %v", filePath, err)
		return nil
	}

	cfg := &config.Pipeline{}
	err = protojson.Unmarshal(data, cfg)
	if err != nil {
		log.Printf("Error unmarshalling config file %s: %v", filePath, err)
		return nil
	}

	return cfg
}

func createPipeline(ctx context.Context, cfg *config.Pipeline) {
	fmt.Printf("Starting goroutine for pipeline: %s\n", cfg.GetName())

	fetcherObj, err := createFetcher(cfg.GetName(), cfg.GetDefinition().GetFrom())
	if err != nil {
		log.Printf("Failed to creeate fetcher: %s", err)
		return
	}
	if fetcherObj == nil {
		return
	}

	table, err := fetcherObj.Fetch(ctx)
	if err != nil {
		log.Printf("Error during fetch for pipeline: %s, error: %v", cfg.GetName(), err)
		return
	}

	t2, err:=processTransformers(ctx, cfg.GetName(), cfg.Definition.GetTransformers(), table)
	if err!=nil{
		log.Printf("process transfomer: %s", err)
		return
	}
	processDrivers(ctx, cfg.GetName(), cfg.GetDefinition().GetDrivers(), t2)

	// processForks(ctx)
	//
	fmt.Printf("Finished goroutine for pipeline: %s\n", cfg.GetName())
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

	return nil, fmt.Errorf("Error creating fetcher for pipeline: %s, unknown source type", name)
}

func processDrivers(ctx context.Context, name string, drivers []*config.Destination, table *pipelinedata.Table) {
	for _, driver := range drivers {
		driverObj := createDriver(name, driver)

		if err := driverObj.Drive(ctx, table); err != nil { // Pass context and table to driver
			log.Printf("Error during drive for pipeline: %s, error: %v", name, err)
		}
	}
}

func createDriver(name string, dest *config.Destination) driver.Driver {
	if d := dest.GetUfs(); d != nil {
		return driver.NewUFS(d.GetInstance().GetDev(), d.GetColumnMap())
	}
	return nil
}
