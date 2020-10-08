package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	kpb "infra/cmd/package_index/kythe/proto"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type kzipEntry struct {
	path    string
	content []byte
}

func (ip indexPack) mergeExistingKzips(kzipChannel chan<- string) {
	// iterate thru kzip files listed in ip.javaKzips
	var kzips []os.FileInfo

	f, err := os.Open(ip.existingJavaKzips)
	if err != nil {
		log.Fatal(err)
	}
	files, err := f.Readdir(-1)
	defer f.Close()
	if err != nil {
		log.Fatal(err)
	}

	kzips = files[:0]

	for _, file := range files {
		if strings.HasPrefix(file.Name(), ".kzip") {
			kzips = append(kzips, file)
		}
	}

	// Sort by modified time, reversed
	sort.Slice(kzips, func(i, j int) bool { return kzips[j].ModTime().Before(kzips[i].ModTime()) })

	// Send filename to processExistingKzip()
	for _, file := range kzips {
		kzipChannel <- file.Name()
	}

	// Close kzipChannel once done sending.
	close(kzipChannel)
}

func (ip *indexPack) processExistingKzip(kzips <-chan string, kzipWrite chan<- kzipEntry, outputSet *concurrentSet, wg *sync.WaitGroup) {
	defer wg.Done()
loop:
	for kzip := range kzips {
		var unit string
		var files map[string]*zip.File

		r, err := zip.OpenReader(kzip)
		if err != nil {
			log.Printf("Error reading generated zip file %s: %s\n", kzip, err)
		}
		defer r.Close()

		for _, zipInfo := range r.File {
			fName := zipInfo.Name
			//fmt.Println("processExistingKzip: ", fName)
			segments := strings.Split(fName, "/")

			if len(segments) != 3 || segments[len(segments)-1] == "" {
				continue
			}

			if string(segments[1]) == "units" {
				if unit == "" {
					log.Printf("Ignoring kzip file as more than one unit in kzip file %s.\n", fName)
					continue loop
				}
				unit = zipInfo.Name
			} else if segments[1] == "files" {
				files[segments[2]] = zipInfo
			} else {
				log.Printf("WARNING: Unexpected file %s in kzip %s.\n", fName, kzip)
			}
		}

		if unit == "" {
			log.Printf("Ignoring kzip file %s as unit file is not found.\n", kzip)
			continue loop
		}

		// Add unit file
		rc, err := os.Open(unit)
		if err != nil {
			log.Printf("Error reading generated zip file %s: %s\n", kzip, err)
			continue loop
		}
		defer rc.Close()
		content, err := ioutil.ReadAll(rc)

		// Units in Java zip archive are json encoded
		// Convert JSON to protobuf
		indexedCompilationProto := &kpb.IndexedCompilation{}
		err = protojson.Unmarshal(content, indexedCompilationProto)
		if err != nil {
			log.Printf("Error parsing JSON\n")
			continue loop
		}
		protoUnit := indexedCompilationProto.GetUnit()
		outputKey := protoUnit.GetOutputKey()

		// Check if outputKey already processed and add if not.
		if !outputSet.Add(outputKey) {
			log.Printf("Duplicated unit \"%s\" (filename: %s)\n", outputKey, kzip)
			continue loop
		}

		if protoUnit != nil && ip.buildConfig != "" {
			injectUnitBuildDetails(ip.ctx, protoUnit, ip.buildConfig)
		}

		unitFileContent, err := proto.Marshal(indexedCompilationProto)
		unitFileContentHash := sha256.Sum256(unitFileContent)
		unitFilePath := filepath.Join(ip.unitsDir, hex.EncodeToString(unitFileContentHash[:]))
		kzipWrite <- kzipEntry{unitFilePath, unitFileContent}

		if ip.verbose {
			log.Printf("Added %s from java kzip\n", unitFilePath)
		}

		for fileName := range files {
			content, err := ioutil.ReadFile(fileName)
			if err != nil {
				panic(err)
			}
			if !ip.hashMaps.Add(fileName, fileName) {
				// File already added.
				continue
			}

			pth := filepath.Join(ip.filesDir, fileName)
			kzipWrite <- kzipEntry{pth, content}
			if ip.verbose {
				log.Printf("Added %s from java kzip\n", pth)
			}
		}

	}
}

// unitFileToKzipEntry prepares the compilationUnits from unitProtoChannel
// to be written to the kzip archive.
func (ip *indexPack) unitFileToKzipEntry(unitProtoChannel <-chan *kpb.CompilationUnit, kzipWriteChannel chan<- kzipEntry, wg *sync.WaitGroup) {
	defer wg.Done()
	//fmt.Println("in unitFileToKzipEntry")
	for unitProto := range unitProtoChannel {
		//fmt.Println("converting unitfile")
		//fmt.Printf("Unit argument: \n%s", unitProto.GetArgument())
		//fmt.Printf("Unit argument string: \n%s", unitProto.String())
		if ip.verbose {
			fmt.Printf("Unit argument: \n%s", unitProto.GetArgument())
		}

		indexedCompilationProto := &kpb.IndexedCompilation{
			Unit: unitProto,
		}

		// Dump the unit in proto wire format.
		content, err := proto.Marshal(indexedCompilationProto)
		//content := proto.(indexedCompilationProto)
		if err != nil {
			panic(err)
		}

		unitFileContentHash := sha256.Sum256(content)
		unitFilePath := filepath.Join(ip.unitsDir, hex.EncodeToString(unitFileContentHash[:]))
		kzipWriteChannel <- kzipEntry{unitFilePath, content}
		if ip.verbose {
			fmt.Printf("Writing compilation unit file %s\n", unitFilePath)
		}
	}
}

// dataFileToKzipEntry prepares the files from dataFileChannel
// to be written to the kzip archive.
func (ip *indexPack) dataFileToKzipEntry(dataFileChannel <-chan string, kzipWriteChannel chan<- kzipEntry, wg *sync.WaitGroup) {
	defer wg.Done()
	//fmt.Println("in dataFileToKzipEntry")
	for fname := range dataFileChannel {
		fname = filepath.Abs(fname)
		//fmt.Println("converting datafile", fname)

		if _, ok := ip.hashMaps.Filehash(fname); !ok {
			if _, err := os.Stat(fname); os.IsNotExist(err) {
				fmt.Printf("Missing %s\n", fname)
				return
			}

			content, err := ioutil.ReadFile(fname)
			if err != nil {
				panic(err)
			}
			hashByte := sha256.Sum256(content)
			hash := hex.EncodeToString(hashByte[:])

			if !ip.hashMaps.Add(fname, hash) {
				fmt.Printf("WARNING: not including source file: %s\n", fname)
				return
			}

			hashFname := filepath.Join(ip.filesDir, hash)

			if ip.verbose {
				fmt.Printf("Including source file %s as %s for compilation\n", fname, hashFname)
			}

			kzipWriteChannel <- kzipEntry{hashFname, content}
		}
	}
}

// writeToKzip takes kzipEntries from kzipEntry and writes the info to the kzip archive.
// Run by a single goroutine.
func (ip *indexPack) writeToKzip(entries <-chan kzipEntry, wg *sync.WaitGroup) {
	// Create kzip.
	defer wg.Done()
	kzip, err := os.Create(ip.outputFile)
	if err != nil {
		panic(fmt.Sprintf("Kzip could not be created: %v", err))
	}
	defer kzip.Close()

	// Create the directories inside kzip.
	w := zip.NewWriter(kzip)
	w.Create(ip.filesDir)
	w.Create(ip.unitsDir)
	defer w.Close()

	// Write kzip entries into kzip.
	for entry := range entries {
		f, err := w.Create(entry.path) // TODO may need to make relative path vs absolute
		if err != nil {
			log.Fatal(err)
		}
		//fmt.Println("writeToKzip at ", entry.path)
		_, err = f.Write(entry.content)
		//fmt.Println("wrote at ", entry.path)
		if err != nil {
			log.Fatal(err)
		}
	}
}
