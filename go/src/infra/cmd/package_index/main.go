package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	kpb "infra/cmd/package_index/kythe/proto"

	"go.chromium.org/luci/common/data/stringset"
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
	checkoutFlag      = flag.String("checkout_dir", "", "Root of the repository.")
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

	if *checkoutFlag == "" {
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
	if _, err := os.Stat(*outputFlag); err == nil { // Old kzip exists.
		err = os.Remove(*outputFlag)
		if err != nil {
			panic(err)
		}
	}

	fmt.Printf("%s: Index generation...\n", time.Now().Format("15:04:05"))

	var wgMain sync.WaitGroup
	ctx := context.Background()
	rootPath, err := filepath.Abs(filepath.Join(*checkoutFlag, ".."))
	if err != nil {
		panic(err)
	}

	ip := *newIndexPack(ctx, *outputFlag, rootPath, *compDBFlag, *gnFlag, *existingKzipsFlag,
		*corpusFlag, *buildFlag, *outDirFlag, *verboseFlag)

	chanSize := 50000

	// Merge existing kzips
	var kzipSet concurrentSet
	kzipSet.set = stringset.New(0)

	var writewg sync.WaitGroup
	kzipWriteChannel := make(chan kzipEntry, chanSize)

	javaKzipChannel := make(chan string, chanSize)
	go ip.mergeExistingKzips(javaKzipChannel)
	for i := 0; i <= 1000; i++ {
		writewg.Add(1)
		go ip.processExistingKzip(javaKzipChannel, kzipWriteChannel, &kzipSet, &writewg)
	}

	// Parse and process compdb/clang files
	unitProtoChannel := make(chan *kpb.CompilationUnit, chanSize)
	dataFileChannel := make(chan string, chanSize)

	var unitwg sync.WaitGroup
	var datawg sync.WaitGroup

	/*
		clangProcessChannel := make(chan clangProcessInfo, chanSize)
		defer close(clangProcessChannel)

		wgMain.Add(1)
		go ip.parseCompDb(dataFileChannel, clangProcessChannel, &wgMain)
		for i := 0; i <= 1000; i++ {
			wgMain.Add(1)
			go ip.processClangTarget(clangProcessChannel, unitProtoChannel, &wgMain)
		}
	*/

	// Parse and process gnTargets files
	gnTargetChannel := make(chan *gnTargetInfo, chanSize)
	go ip.parseGnTargets(gnTargetChannel)

	for i := 0; i <= 1000; i++ {
		unitwg.Add(1)
		datawg.Add(1)
		go ip.processGnTarget(processors, gnTargetChannel, unitProtoChannel, dataFileChannel, &unitwg, &datawg)
	}

	go func(unitwg *sync.WaitGroup) {
		unitwg.Wait()
		close(unitProtoChannel)
	}(&unitwg)

	go func(datawg *sync.WaitGroup) {
		datawg.Wait()
		close(dataFileChannel)
	}(&datawg)

	// Data file and unit proto processing.
	for i := 0; i <= 1000; i++ {
		writewg.Add(2)
		go ip.dataFileToKzipEntry(dataFileChannel, kzipWriteChannel, &writewg)
		go ip.unitFileToKzipEntry(unitProtoChannel, kzipWriteChannel, &writewg)
	}

	go func(writewg *sync.WaitGroup) {
		writewg.Wait()
		close(kzipWriteChannel)
	}(&writewg)

	// Writing data to kzip.
	wgMain.Add(1)
	go ip.writeToKzip(kzipWriteChannel, &wgMain)

	fmt.Println("waiting")
	wgMain.Wait()

	if !*filepathsFlag {
		// Clean up the *.filepaths files.
		removeFilepathsFiles(ip.ctx, filepath.Join(rootPath, "src"))
	}

	fmt.Printf("%s: Done.\n", time.Now().Format("15:04:05"))
	os.Exit(0)
}
