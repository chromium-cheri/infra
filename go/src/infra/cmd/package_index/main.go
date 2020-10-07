package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"time"

	apb "kythe.io/kythe/proto/analysis_go_proto"
)

var errNotSupported = errors.New("not supported")

var processors = []func(*indexPack, *gnTargetInfo) (*processedTarget, error){protoTargetProcessor, mojomTargetProcessor}

var (
	outputFlag        = flag.String("path_to_archive_output", "", "Path to index pack archive to be generated.")
	compDBFlag        = flag.String("path_to_compdb", "", "Path to the compilation database.")
	gnFlag            = flag.String("path_to_gn_targets", "", "Path to the gn targets json file.")
	corpusFlag        = flag.String("corpus", "", "Kythe corpus to use for the vname.")
	existingKzipsFlag = flag.String("path_to_java_kzips", "", "Path to already generated java kzips which will be included in the final index pack.")
	buildFlag         = flag.String("build_config", "", "Build config to use in the unit file.")
	rootFlag          = flag.String("checkout_dir", "", "Root of the repository.")
	outDirFlag        = flag.String("out_dir", "src/out/Debug", "Output directory from which compilation is run.")
	filepathsFlag     = flag.Bool("keep_filepaths_files", false, "Keep the .filepaths files used for index pack generation.")
	verboseFlag       = flag.Bool("verbose", false, "Print the details of every file being written to the index pack.")
)

func validateFlags() {
	missing := false

	if *outputFlag == "" {
		fmt.Println("path_to_archive_output flag required.")
		missing = true
	}

	if *compDBFlag == "" {
		fmt.Println("path_to_compdb flag required.")
		missing = true
	}

	if *gnFlag == "" {
		fmt.Println("path_to_gn_targets flag required.")
		missing = true
	}

	if *corpusFlag == "" {
		fmt.Println("corpus flag required.")
		missing = true
	}

	if *rootFlag == "" {
		fmt.Println("checkout_dir flag required.")
		missing = true
	}

	if missing {
		log.Fatal("Missing flags.")
	}
}

func main() {
	flag.Parse()
	validateFlags()

	// Remove the old zip archive (if it exists). This avoids the new index
	// pack being added to the old zip archive.
	if _, err := os.Stat(*outputFlag); err == nil {
		os.Remove(*outputFlag)
	}

	fmt.Printf("%s: Index generation...\n", time.Now().Format("15:04:05"))

	ctx := context.Background()
	rootPath := path.Clean(filepath.Join(*rootFlag, ".."))
	ip := *newIndexPack(ctx, *outputFlag, rootPath, *compDBFlag, *gnFlag, *existingKzipsFlag,
		*corpusFlag, *buildFlag, *outDirFlag, *verboseFlag)

	// Merge existing kzips
	var cs concurrentSet
	javaKzipChannel := make(chan string)
	defer close(javaKzipChannel)
	kzipWriteChannel := make(chan kzipEntry)
	defer close(kzipWriteChannel)
	go ip.mergeExistingKzips(javaKzipChannel)
	for i := 0; i <= 1000; i++ {
		go ip.processExistingKzip(javaKzipChannel, kzipWriteChannel, cs)
	}

	unitProtoChannel := make(chan *apb.CompilationUnit)
	defer close(unitProtoChannel)
	dataFileChannel := make(chan string)
	defer close(dataFileChannel)

	// Parse and process compdb/clang files
	clangProcessChannel := make(chan clangProcessInfo)
	defer close(clangProcessChannel)
	go ip.parseCompDb(dataFileChannel, clangProcessChannel)
	for i := 0; i <= 1000; i++ {
		go ip.processClangTarget(clangProcessChannel, unitProtoChannel)
	}

	// Parse and process gnTargets files
	gnTargetChannel := make(chan *gnTargetInfo)
	defer close(gnTargetChannel)
	go ip.parseGnTargets(gnTargetChannel)
	for i := 0; i <= 1000; i++ {
		go ip.processGnTarget(processors, gnTargetChannel, unitProtoChannel, dataFileChannel)
	}

	// Data file and unit file processing
	for i := 0; i <= 1000; i++ {
		go ip.dataFileToKzipEntry(dataFileChannel, kzipWriteChannel)
		go ip.unitFileToKzipEntry(unitProtoChannel, kzipWriteChannel)
	}

	// Kzip writing
	go ip.writeToKzip(kzipWriteChannel)

	if !*filepathsFlag {
		// Clean up the *.filepaths files.
		removeFilepathsFiles(ip.ctx, filepath.Join(rootPath, "src"))
	}

	fmt.Printf("%s: Done.\n", time.Now().Format("15:04:05"))
	os.Exit(0)
}
