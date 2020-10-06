package main

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/logging"
)

// indexPack contains information necessary to assemble the kzip.
type indexPack struct {
	// Command line flags:
	outputFile        string
	rootPath          string
	compDbPath        string
	gnTargetsPath     string
	existingJavaKzips string
	corpus            string
	buildConfig       string
	outDir            string
	verbose           bool

	hashMaps *fileHashMap // mapping to and from a filename and its content hash

	kzip     *zip.Writer
	filesDir string // directory of data files relative to kzip
	unitsDir string // directory of unit files relative to kzip

	ctx context.Context
}

// newIndexPack returns a new indexPack struct.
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

	ip.kzip = zip.NewWriter(kzipFile)
	indexDir := "kzip"
	ip.filesDir = filepath.Join(indexDir, "files/")
	ip.unitsDir = filepath.Join(indexDir, "pbunits/")

	// Create the directories inside kzip.
	ip.kzip.Create("files/")
	ip.kzip.Create("pbunits/")
	defer ip.kzip.Close()

	return ip
}
