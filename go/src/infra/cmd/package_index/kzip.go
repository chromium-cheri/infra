package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	kpb "infra/cmd/package_index/kythe/proto"
)

// The kzip directories to write data files and compilation units into.
var filesDir = "kzip/files/"
var unitsDir = "kzip/pbunits/"

// kzipEntry stores the path to a file to be written in the kzip and its contents.
type kzipEntry struct {
	path    string
	content []byte
}

// mergeExistingKzips iterates through files inside existingJavaKzipsPath
// and sends existing kzip files to kzipChannel to be processed.
//
// There might be more than one kzip file for the same target. This happens
// when arguments to javac change and ninja can't remove dynamically generated
// kzip file.
//
// Sort by modified time, and discard older targets in processExistingKzips
// that have the same output key.
func (ip *indexPack) mergeExistingKzips(existingKzipChannel chan<- string) {
	f, err := os.Open(ip.existingJavaKzipsPath)
	if err != nil {
		panic(fmt.Sprintf("Could not open existing java kzip directory: %v", err))
	}
	files, err := f.Readdir(-1)
	defer f.Close()
	if err != nil {
		panic(fmt.Sprintf("Could not read existing java kzip directory: %v", err))
	}

	var kzips []os.FileInfo
	for _, file := range files {
		if filepath.Ext(file.Name()) == ".kzip" {
			kzips = append(kzips, file)
		}
	}

	// Sort by modified time, reversed.
	sort.Slice(kzips, func(i, j int) bool {
		return kzips[j].ModTime().Before(kzips[i].ModTime())
	})
	for _, file := range kzips {
		existingKzipChannel <- filepath.Join(ip.existingJavaKzipsPath, file.Name())
	}

	close(existingKzipChannel)
}

// processExistingKzips reads existing kzips then extracts and sends compilation
// units to be written to the final kzip output.
//
// Since processExistingKzips is executed by multiple goroutines, outputSet
// is used to keep track of units already processed based on their output keys.
func (ip *indexPack) processExistingKzips(ctx context.Context, existingKzipChannel <-chan string, kzipEntryChannel chan<- kzipEntry, outputSet *ConcurrentSet, wg *sync.WaitGroup) {
	defer wg.Done()
loop:
	for kzip := range existingKzipChannel {
		// kzip should contain following structure:
		//
		// foo/
		// foo/files
		// foo/files/bar
		// foo/units
		// foo/units/bar
		//
		// We only care for foo/files/* and foo/units/* and we expect only one file
		// in foo/units/ directory.
		var unit *zip.File
		files := make(map[string]*zip.File)

		r, err := zip.OpenReader(kzip)
		if err != nil {
			panic(fmt.Sprintf("Error reading generated zip file %s: %s", kzip, err))
		}
		defer r.Close()

		for _, zipInfo := range r.File {
			fName := zipInfo.Name
			segments := strings.Split(fName, "/")

			if len(segments) != 3 || segments[len(segments)-1] == "" {
				continue
			}

			if segments[1] == "units" {
				if unit != nil {
					logging.Infof(ctx, "Ignoring kzip file as more than one unit in kzip file %s.", fName)
					continue loop
				}
				unit = zipInfo
			} else if segments[1] == "files" {
				files[segments[2]] = zipInfo
			} else {
				logging.Warningf(ctx, "Unexpected file %s in kzip %s.", fName, kzip)
			}
		}

		if unit == nil {
			logging.Infof(ctx, "Ignoring kzip file %s as unit file is not found.", kzip)
			continue loop
		}

		// Add unit file.
		rc, err := unit.Open()
		if err != nil {
			logging.Warningf(ctx, "Error opening generated zip file unit %s: %s", kzip, err)
			continue loop
		}
		defer rc.Close()

		content := make([]byte, unit.UncompressedSize64)
		_, err = io.ReadFull(rc, content)
		if err != nil {
			logging.Warningf(ctx, "Error reading generated zip file unit %s: %s", kzip, err)
			continue loop
		}

		// Units in Java zip archive are json encoded.
		// Convert JSON to protobuf.
		indexedCompilationProto := &kpb.IndexedCompilation{}
		err = protojson.Unmarshal(content, indexedCompilationProto)
		if err != nil {
			logging.Warningf(ctx, "Error parsing JSON")
			continue loop
		}
		protoUnit := indexedCompilationProto.GetUnit()
		outputKey := protoUnit.GetOutputKey()

		// Check if outputKey has already been processed and add if not.
		if !outputSet.Add(outputKey) {
			logging.Infof(ctx, "Duplicated unit \"%s\" (filename: %s)", outputKey, kzip)
			continue loop
		}

		if protoUnit != nil && ip.buildConfig != "" {
			injectUnitBuildDetails(ip.ctx, protoUnit, ip.buildConfig)
		}

		unitFileContent, err := proto.Marshal(indexedCompilationProto)
		unitFileContentHash := sha256.Sum256(unitFileContent)
		unitFilePath := filepath.Join(unitsDir, hex.EncodeToString(unitFileContentHash[:]))
		kzipEntryChannel <- kzipEntry{unitFilePath, unitFileContent}

		if ip.verbose {
			logging.Infof(ctx, "Added %s from java kzip", unitFilePath)
		}

		for _, file := range files {
			rc, err = file.Open()
			if err != nil {
				panic(fmt.Sprintf("Error opening generated zip file %s: %s", kzip, err))
			}

			content = make([]byte, file.UncompressedSize64)
			_, err = io.ReadFull(rc, content)
			if err != nil {
				panic(fmt.Sprintf("Error reading generated zip file %s: %s", kzip, err))
			}

			if !ip.hashMaps.Add(file.Name, file.Name) {
				// File already added.
				continue
			}

			kzipEntryChannel <- kzipEntry{file.Name, content}
			if ip.verbose {
				logging.Infof(ctx, "Added %s from java kzip", file.Name)
			}

			rc.Close()
		}

	}
}

// unitFileToKzipEntry takes compilationUnits from unitProtoChannel and
// creates a kzipEntry to be written to the kzip archive.
func (ip *indexPack) unitFileToKzipEntry(ctx context.Context, unitProtoChannel <-chan *kpb.CompilationUnit, kzipEntryChannel chan<- kzipEntry, wg *sync.WaitGroup) {
	defer wg.Done()
	for unitProto := range unitProtoChannel {
		if ip.verbose {
			logging.Infof(ctx, "Unit argument: %s", unitProto.GetArgument())
		}

		indexedCompilationProto := &kpb.IndexedCompilation{
			Unit: unitProto,
		}

		// Dump the unit in proto wire format.
		content, err := proto.Marshal(indexedCompilationProto)
		if err != nil {
			panic(fmt.Sprintf("Could not marshal indexed compilation proto: %v", err))
		}

		unitFileContentHash := sha256.Sum256(content)
		unitFilePath := filepath.Join(unitsDir, hex.EncodeToString(unitFileContentHash[:]))
		kzipEntryChannel <- kzipEntry{unitFilePath, content}
		if ip.verbose {
			logging.Infof(ctx, "Writing compilation unit file %s", unitFilePath)
		}
	}
}

// dataFileToKzipEntry takes files from dataFileChannel and
// creates a kzipEntry to be written to the kzip archive.
func (ip *indexPack) dataFileToKzipEntry(ctx context.Context, dataFileChannel <-chan string, kzipEntryChannel chan<- kzipEntry, wg *sync.WaitGroup) {
	defer wg.Done()
	for fname := range dataFileChannel {
		fname, err := filepath.Abs(fname)
		if err != nil {
			panic(fmt.Sprintf("Data file path %s could not be converted to absolute path: %v", fname, err))
		}

		if _, ok := ip.hashMaps.Filehash(fname); !ok {
			if _, err := os.Stat(fname); os.IsNotExist(err) {
				continue
			}

			content, err := ioutil.ReadFile(fname)
			if err != nil {
				panic(fmt.Sprintf("Data file %s could not be read: %v", fname, err))
			}
			hashByte := sha256.Sum256(content)
			hash := hex.EncodeToString(hashByte[:])

			if !ip.hashMaps.Add(fname, hash) {
				logging.Warningf(ctx, "Not including source file: %s", fname)
				otherFname, ok := ip.hashMaps.Filename(hash)
				if ok {
					logging.Warningf(ctx, "because it has the same hash as: %s", otherFname)
				}
				continue
			}

			hashFname := filepath.Join(filesDir, hash)
			if ip.verbose {
				logging.Infof(ctx, "Including source file %s as %s for compilation", fname, hashFname)
			}

			kzipEntryChannel <- kzipEntry{hashFname, content}
		}
	}
}

// writeToKzip first creates the kzip file with the appropriate directory structure
// and writes kzipEntries to the kzip archive.
func (ip *indexPack) writeToKzip(kzipEntryChannel <-chan kzipEntry, wg *sync.WaitGroup) {
	defer wg.Done()
	kzip, err := os.Create(ip.outputFile)
	if err != nil {
		panic(fmt.Sprintf("Kzip could not be created: %v", err))
	}
	defer kzip.Close()

	// Create the directories inside kzip.
	w := zip.NewWriter(kzip)
	w.Create("kzip/")
	w.Create(filesDir)
	w.Create(unitsDir)
	defer w.Close()

	// Write kzip entries into kzip.
	for entry := range kzipEntryChannel {
		f, err := w.Create(entry.path)
		if err != nil {
			panic(fmt.Sprintf("Kzip entry could not be created: %v", err))
		}
		_, err = f.Write(entry.content)
		if err != nil {
			panic(fmt.Sprintf("Kzip content could not be written: %v", err))
		}
	}
}
