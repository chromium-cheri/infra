package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	kpb "infra/cmd/package_index/kythe/proto"

	"go.chromium.org/luci/common/data/stringset"
)

// protoImportRe is used for finding required_input for a Proto target, by finding the imports in
// its source. Import spec:
// https://developers.google.com/protocol-buffers/docs/reference/proto3-spec#import_statement
var protoImportRe = regexp.MustCompile(`(?m)^\s*import\s*(?:weak|public)?\s*"([^"]*)\s*";`)

type protoTarget struct {
	allFiles    []string
	sources     []interface{}
	args        []interface{}
	rootDir     string
	outDir      string
	protoPaths  []string
	metaDirs    []string
	corpus      string
	buildConfig string
	filehashes  *fileHashMap
	ctx         context.Context
}

// newProtoTarget initializes a new protoTarget struct.
func newProtoTarget(ctx context.Context, t map[string]interface{}, rootDir, outDir, corpus, buildConfig string, filehashes *fileHashMap) *protoTarget {
	sources, ok := t["sources"]
	if !ok {
		log.Fatal("error")
	}

	if !strings.HasPrefix(outDir, "src") {
		log.Fatal("error")
	}

	p := &protoTarget{}
	p.ctx = ctx
	p.corpus = corpus
	p.buildConfig = buildConfig
	p.filehashes = filehashes
	p.sources = sources.([]interface{})
	p.rootDir = rootDir
	p.outDir = outDir
	if args, ok := t["args"]; ok {
		p.args = args.([]interface{})
	}

	for i := 0; i < len(p.args)-1; i++ {
		nextArg := p.args[i+1].(string)
		if p.args[i] == "--proto-in-dir" {
			p.protoPaths = append(p.protoPaths, p.normpath(nextArg))
		} else if p.args[i] == "--cc-out-dir" {
			// Additional Kythe metadata files need to be included as required_file.
			p.metaDirs = append(p.metaDirs, p.normpath(nextArg))
		}
	}

	importDirPrefix := "--import-dir="
	for _, arg := range p.args {
		argString := arg.(string)
		if strings.HasPrefix(argString, importDirPrefix) {
			p.protoPaths = append(p.protoPaths, p.normpath(argString[len(importDirPrefix):]))
		}
	}

	if len(p.protoPaths) == 0 {
		p.protoPaths = append(p.protoPaths, filepath.Join(rootDir, outDir))
	}

	return p
}

// getUnit retrieves a compilation unit for the target.
//
// Returns:
// 	*kpb.CompilationUnit for target
func (p protoTarget) getUnit() *kpb.CompilationUnit {
	unitProto := &kpb.CompilationUnit{}
	var sourceFiles []string
	for _, source := range p.sources {
		sourceFiles = append(sourceFiles,
			convertPathToForwardSlashes(convertGnPath(p.ctx, source.(string), p.outDir)))
	}

	// args are for protoc_wrapper.py and not protoc. Extract only --proto-in-dir.
	for i := 0; i < len(p.args)-1; i++ {
		if p.args[i] == "--proto-in-dir" || p.args[i] == "--import-dir" {
			unitProto.Argument = append(unitProto.Argument, "--proto_path", p.args[i+1].(string))
		}
	}

	// Use sort to make it deterministic, used for unit tests
	sort.Strings(sourceFiles)
	for _, source := range sourceFiles {
		unitProto.SourceFile = append(unitProto.SourceFile, source)
		// Append to arguments since original source argument needs to be modified.
		unitProto.Argument = append(unitProto.Argument, source)
	}

	unitProto.VName = &kpb.VName{Corpus: p.corpus, Language: "protobuf"}
	if p.buildConfig != "" {
		injectUnitBuildDetails(p.ctx, unitProto, p.buildConfig)
	}

	// Use sort to make it deterministic, used for unit tests
	files := p.getFiles()
	sort.Strings(files)
	for _, f := range files {
		if _, ok := p.filehashes.Filehash(f); !ok {
			// Indexer can't recover from such error so don't bother with unit creation.
			fmt.Printf("WARNING: missing file %s in filehashes, skipping unit completely.\n", f)
			return nil
		}

		//fmt.Println("getfiles f: ", f)
		//fmt.Println("getfiles p.rootidr: ", p.rootDir)
		f, err := filepath.Abs(f)
		if err != nil {
			panic(err)
		}

		//fmt.Println("getfiles abs f: ", f)
		//fmt.Println("getfiles p.rootidr: ", p.rootDir)

		vnamePath, err := filepath.Rel(f, p.rootDir)
		if err != nil {
			panic(err)
		}

		infoPath, err := filepath.Rel(f, filepath.Join(p.rootDir, p.outDir))
		if err != nil {
			panic(err)
		}

		h, ok := p.filehashes.Filehash(f)
		if !ok {
			panic(fmt.Sprintf("file %s was not found", f))
		}

		requiredInput := &kpb.CompilationUnit_FileInput{
			VName: &kpb.VName{
				Corpus: p.corpus,
				Path:   convertPathToForwardSlashes(vnamePath),
			},
			Info: &kpb.FileInfo{
				Digest: h,
				Path:   convertPathToForwardSlashes(infoPath),
			},
		}

		unitProto.RequiredInput = append(unitProto.GetRequiredInput(), requiredInput)
	}

	return unitProto
}

// getFiles retrieves a list of all files that are required for compilation of a target.
// Returns a list of all included files, in their absolute paths.
func (p protoTarget) getFiles() []string {
	if len(p.allFiles) == 0 {
		var paths []string

		// Use absolute paths as it makes things easier. gn_target sources start
		// with // so that needs to be stripped.
		for _, source := range p.sources {
			src := source.(string)
			/*
				fmt.Println("src getfiles:", src)
				fmt.Println("src outDir:", p.outDir)
				fmt.Println("src rootDir:", p.rootDir)
				fmt.Println("src convertGnPath(p.ctx, src, p.outDir):", convertGnPath(p.ctx, src, p.outDir))
				fmt.Println("src filepath.Join(p.rootDir, p.outDir, convertGnPath(p.ctx, src, p.outDir)):", filepath.Join(p.rootDir, p.outDir, convertGnPath(p.ctx, src, p.outDir)))
			*/
			p, err := filepath.Abs(filepath.Join(p.rootDir, p.outDir, convertGnPath(p.ctx, src, p.outDir)))
			//fmt.Println("p getfiles:", p)
			if err != nil {
				panic(err)
			}
			paths = append(paths, p)
		}

		allFiles := stringset.New(0)

		for len(paths) > 0 {
			pth := paths[0]
			paths = paths[1:]
			if allFiles.Has(pth) {
				// Already processed.
				continue
			}
			allFiles.Add(pth)
			for _, imp := range findImports(p.ctx, protoImportRe, pth, p.protoPaths) {
				paths = append(paths, imp)
				//fmt.Println("imp", imp)
			}
		}

		// Include metadata files.
		for _, metaDir := range p.metaDirs {
			if _, err := os.Stat(metaDir); os.IsNotExist(err) {
				fmt.Printf("WARNING: Protobuf meta directory not found: %s\n", metaDir)
				continue
			}

			f, err := os.Open(metaDir)
			if err != nil {
				log.Fatal(err)
			}
			files, err := f.Readdirnames(-1)
			defer f.Close()
			for _, fname := range files {
				if strings.HasSuffix(fname, ".meta") {
					allFiles.Add(filepath.Join(metaDir, fname))
				}
			}
		}

		p.allFiles = allFiles.ToSlice()
	}

	return p.allFiles
}

// protoTargetProcessor takes in a target and either returns an error if the target
// isn't a proto target or returns a processedTarget struct.
func protoTargetProcessor(ip *indexPack, t *gnTargetInfo) (*processedTarget, error) {
	if !t.IsProtoTarget() {
		return nil, errNotSupported
	}

	p := newProtoTarget(ip.ctx, t.target, ip.rootPath, ip.outDir, ip.corpus, ip.buildConfig, ip.hashMaps)
	return &processedTarget{p.getUnit(), p.getFiles()}, nil
}

func (t *gnTargetInfo) IsProtoTarget() bool {
	script, ok := t.target["script"]
	if !ok {
		return false
	}
	s := script.(string)
	return ok && strings.HasSuffix(s, "/protoc_wrapper.py")
}

// normpath is a helper function that returns a clean path of
// argPath relative to the protoTarget.
func (p protoTarget) normpath(argPath string) string {
	r, err := filepath.Abs(filepath.Join(p.rootDir, p.outDir, argPath))
	if err != nil {
		panic(err)
	}
	return r
}
