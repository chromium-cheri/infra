package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"

	"go.chromium.org/infra/fleet_pipeline/internal/fetcher"
	"go.chromium.org/infra/fleet_pipeline/internal/driver"
)

func main() {
	ctx := context.Background()
	filePath := flag.String("file", "", "Path to the file (local or GCS object path)")
	flag.Parse()

	if *filePath == "" {
		log.Fatal("Please provide the file path using the -file flag.")
	}

	var source fetcher.FileSource
	if strings.HasPrefix(*filePath, "gs://") {
		// GCS file path: gs://bucket/object
		parts := strings.SplitN(strings.TrimPrefix(*filePath, "gs://"), "/", 2)
		if len(parts) != 2 {
			log.Fatalf("Invalid GCS path: %s", *filePath)
		}
		source = &fetcher.GCSFile{BucketName: parts[0], ObjectName: parts[1]}
	} else {
		// Local file path
		source = &fetcher.LocalFile{FilePath: *filePath}
	}

	var parser fetcher.FileParser
	if strings.HasSuffix(*filePath, ".json") {
		parser = fetcher.JSONParser
	} else if strings.HasSuffix(*filePath, ".csv") {
		parser = fetcher.CSVParser
	} else {
		log.Fatalf("Unsupported file type: %s", *filePath)
	}

	fileFetcher := fetcher.NewFileFetcher(source, parser)
	table, err := fileFetcher.Fetch(ctx)
	if err != nil {
		log.Fatalf("Failed to fetch data: %v", err)
	}

	// Print the table (or use it as needed)
	fmt.Printf("Columns: %v\n", table.Columns)
	fmt.Printf("Rows: %v\n", table.Rows)

	driver := driver.NewUFS(driver.DevInstance, map[string]string {"name": "dut_name", "state": "new_state"})
	if err:= driver.Drive(ctx, table); err!=nil{
		fmt.Printf("exec: %s", err)
	}
}
