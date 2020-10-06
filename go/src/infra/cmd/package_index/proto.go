package main

import (
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/luci/luci-go/common/data/stringset"
	"kythe.io/kythe/proto/analysis_go_proto"
)

// protoImportRe is used for finding required_input for a Proto target, by finding the imports in
// its source. Import spec:
// https://developers.google.com/protocol-buffers/docs/reference/proto3-spec#import_statement
var protoImportRe = regexp.MustCompile(`(?m)^\s*import\s*(?:weak|public)?\s*"([^"]*)\s*";`)

type protoTarget struct {
	allFiles   []string
	sources    []string
	args       []string
	rootDir    string
	outDir     string
	protoPaths []string
	metaDirs   []string
}

// newProtoTarget initializes a new protoTarget struct.
func newProtoTarget(t gnTarget, rootDir, outDir string) *protoTarget {
	sources, ok := t["sources"]
	if !ok {
		log.Fatal("error")
	}

	if !strings.HasPrefix(outDir, "src") {
		log.Fatal("error")
	}

	p := &protoTarget{}
	p.sources = sources.([]string)
	p.rootDir = rootDir
	p.outDir = outDir
	if args, ok := t["args"]; ok {
		p.args = args.([]string)
	}

	for i := 0; i < len(p.args)-1; i++ {
		if p.args[i] == "--proto-in-dir" {
			p.protoPaths = append(p.protoPaths, p.normpath(p.args[i+1]))
		} else if p.args[i] == "--cc-out-dir" {
			// Additional Kythe metadata files need to be included as required_file.
			p.metaDirs = append(p.metaDirs, p.normpath(p.args[i+1]))
		}
	}

	importDirPrefix := "--import-dir="
	for _, arg := range p.args {
		if strings.HasPrefix(arg, importDirPrefix) {
			p.protoPaths = append(p.protoPaths, p.normpath(arg[len(importDirPrefix):]))
		}
	}

	if len(p.protoPaths) == 0 {
		p.protoPaths = append(p.protoPaths, filepath.Join(rootDir, outDir))
	}

	return p
}

// getUnit retrieves a compilation unit for the target.
// Args:
// 	corpus: string
// 	filehashes: map of filename to hash, to avoid recomputing
// 	build_config: string
//
// Returns:
// 	*compilationUnit for target
func (p protoTarget) getUnit(corpus, buildConfig string, filehashes fileHashMap) *compilationUnit {
	var unitProto compilationUnit
	var sourceFiles []string
	for _, source := range p.sources {
		sourceFiles = append(sourceFiles,
			convertPathToForwardSlashes(convertGnPath(source, p.outDir)))
	}

	// args are for protoc_wrapper.py and not protoc. Extract only --proto-in-dir.
	for i := 0; i < len(p.args)-1; i++ {
		if p.args[i] == "--proto-in-dir" || p.args[i] == "--import-dir" {
			unitProto.Argument = append(unitProto.Argument, "--proto_path", p.args[i+1])
		}
	}

	// Use sort to make it deterministic, used for unit tests
	sort.Strings(sourceFiles)
	for _, source := range sourceFiles {
		unitProto.SourceFile = append(unitProto.SourceFile, source)
		// Append to arguments since original source argument needs to be modified.
		unitProto.Argument = append(unitProto.Argument, source)
	}

	unitProto.VName.Corpus = corpus
	unitProto.VName.Language = "protobuf"
	if buildConfig != "" {
		injectUnitBuildDetails(unitProto, buildConfig)
	}

	// Use sort to make it deterministic, used for unit tests
	files := p.getFiles()
	sort.Strings(files)
	for _, f := range files {
		if _, ok := filehashes.Filehash(f); !ok {
			// Indexer can't recover from such error so don't bothe with unit creation.
			fmt.Println("WARNING: missing file %s in filehashes, skipping unit completely.", f)
			return nil
		}

		var requiredInput analysis_go_proto.CompilationUnit_FileInput
		requiredInput.GetVName().Corpus = corpus
		requiredInput.GetVName().Path = ConvertPathToForwardSlashes(filepath.Rel(path.Clean(f), p.rootDir))
		requiredInput.GetInfo().Path = ConvertPathToForwardSlashes(filepath.Rel(f, filepath.Join(p.rootDir, p.outDir)))

		h, ok := filehashes.Filehash(f)
		requiredInput.GetInfo().Digest = h

		unitProto.RequiredInput = append(unitProto.GetRequiredInput(), &requiredInput)
	}

	return &unitProto
}

// getFiles retrieves a list of all files that are required for compilation of a target.
// Returns a list of all included files, in their absolute paths.
func (p protoTarget) getFiles() []string {
	if len(p.allFiles) == 0 {
		var paths []string

		// Use absolute paths as it makes things easier. gn_target sources start
		// with // so that needs to be stripped.
		for _, source := range p.sources {
			paths = append(paths, filepath.Join(p.rootDir, p.outDir, convertGnPath(source, p.outDir)))
		}

		allFiles := stringset.Set

		for len(paths) > 0 {
			pth := paths[0]
			paths = paths[1:]
			if allFiles.Has(pth) {
				// Already processed.
				continue
			}
			allFiles.Add(pth)
			for _, imp := range FindImports(protoImportRe, pth, p.protoPaths) {
				paths = append(paths, imp)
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

	p := newProtoTarget(t.target, ip.rootPath, ip.outDir)
	return &processedTarget{p.getFiles(), p.getUnit()}, nil
}

func (t *gnTargetInfo) IsProtoTarget() bool {
	script, ok := t.target["script"]
	return ok && strings.HasSuffix(script, "/protoc_wrapper.py")
}

// normpath is a helper function that returns a clean path of
// argPath relative to the protoTarget.
func (p protoTarget) normpath(argPath string) string {
	return path.Clean(filepath.Join(p.rootDir, p.outDir, argPath))
}
