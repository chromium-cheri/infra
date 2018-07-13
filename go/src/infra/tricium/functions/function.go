package functions

import (
	"flag"
	"log"
	"path/filepath"
	"strings"

	proto "github.com/golang/protobuf/proto"

	tricium "infra/tricium/api/v1"
)

var (
	inputDir = flag.String("input", "", "Path to root of Tricium input")
	outputDir = flag.String("output", "", "Path to root of Tricium output")
	pathFilters = flag.String("path_filters", "", "Patterns to filter input files")
)

type Function interface {
	Run(*DataManager) error
}

func Main(fn Function) {
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument")
	}

	dm := &DataManager{
		InputDir: *inputDir,
		OutputDir: *outputDir,
	}

	// Parse and validate path_filters.
	if *pathFilters != "" {
		dm.PathFilters = strings.Split(*pathFilters, ",")
		for _, filter := range dm.PathFilters {
			if _, err := filepath.Match(filter, ""); err != nil {
				log.Fatalf("Invalid path_filters pattern %q: %v", filter, err)
			}
		}
	}

	// Run Function.
	if err := fn.Run(dm); err != nil {
		log.Fatalf("Function failed: %v", err)
	}
}

type DataManager struct {
	InputDir string
	OutputDir string
	PathFilters []string
}

func (dm *DataManager) MustReadDataType(input proto.Message) {
	if err := tricium.ReadDataType(dm.InputDir, input); err != nil {
		log.Fatalf("Failed to read input: %v", err)
	}
	log.Printf("Read input data: %#v", input)
}

func  (dm *DataManager) MustWriteDataType(output proto.Message) {
	path, err := tricium.WriteDataType(dm.OutputDir, output)
	if err != nil {
		log.Fatalf("Failed to write output data: %v", err)
	}
	log.Printf("Wrote output data, path: %q, value: %#v", path, output)
}

func (dm *DataManager) FilterFiles(files []*tricium.Data_File) []*tricium.Data_File {
	if len(dm.PathFilters) == 0 {
		return files
	}

	var filtered []*tricium.Data_File
	for _, f := range files {
		for _, filter := range dm.PathFilters {
			if ok, _ := filepath.Match(filter, filepath.Base(f.Path)); ok {
				filtered = append(filtered, f)
				break
			}
		}
	}
	return filtered
}
