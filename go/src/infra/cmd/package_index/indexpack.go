package main

import (
	"archive/zip"
	"context"
	"os"

	"go.chromium.org/luci/common/logging"
)

// indexPack contains the information necessary to assemble the kzip.
type indexPack struct {
	// Path to which the index pack will be written.
	outputFile string
	// Path to the root of the checkout (i.e. the path containing src/). outDir is relative to this.
	rootPath string
	// Path to the compilation database.
	compDbPath string
	// Path to a json file contains gn target information, as produced by 'gn desc --format=json'.
	// See 'gn help desc' for more info.
	gnTargetsPath string
	// Path to java kzips produced by javac_extractor. Units are in json format.
	existingJavaKzips string
	// The corpus to use for the generated Kythe VNames, e.g. 'chromium'.
	// A VName identifies a node in the Kythe index.
	// For more details, see: https://kythe.io/docs/kythe-storage.html
	corpus string
	// The build config to specify in the unit file, e.g. 'android' or 'windows' (optional)
	buildConfig string
	// The output directory from which compilation was run.
	outDir  string
	verbose bool

	// Mapping to and from a filename and its content hash.
	hashMaps *fileHashMap

	// The structure of the kzip is as follows: A root directory (arbitrary name)
	// with two subdirectories. The subdirectory 'files' should contain all
	// source files involved in any compilation unit. The subdirectory 'units'
	// describes the compilation units in proto format.
	kzip     *zip.Writer
	filesDir string
	unitsDir string

	ctx context.Context
}

// newIndexPack initializes a nnew indexPack struct.
func newIndexPack(ctx context.Context, outputFile string, rootPath string, compDbPath string,
	gnTargetsPath string, existingJavaKzips string, corpus string, buildConfig string,
	outDir string, verbose bool) *indexPack {
	// Initialize indexPack with command line flags.
	ip := &indexPack{
		outputFile:        outputFile,
		rootPath:          rootPath,
		compDbPath:        compDbPath,
		gnTargetsPath:     gnTargetsPath,
		existingJavaKzips: existingJavaKzips,
		corpus:            corpus,
		buildConfig:       buildConfig,
		outDir:            outDir,
		verbose:           verbose,
	}

	// Create kzip.
	kzipFile, err := os.Create(outputFile)
	if err != nil {
		logging.Errorf(ctx, "Kzip could not be created:", err)
	}
	defer kzipFile.Close()

	// Create the directories inside kzip.
	ip.kzip = zip.NewWriter(kzipFile)
	ip.filesDir = "files/"
	ip.unitsDir = "pbunits/"
	ip.kzip.Create(ip.filesDir)
	ip.kzip.Create(ip.unitsDir)
	defer ip.kzip.Close()

	return ip
}
