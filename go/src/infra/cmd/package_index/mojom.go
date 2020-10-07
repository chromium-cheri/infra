package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"strings"

	"go.chromium.org/luci/common/data/stringset"
	apb "kythe.io/kythe/proto/analysis_go_proto"
)

// mojomImportRe is used for finding required_input for a Mojom target, by finding the imports in
// its source.
// This could possibly have false positives (e.g. if there's an import in a
// C-style multiline comment), but it shouldn't have any false negatives, which
// is more important here.
var mojomImportRe = regexp.MustCompile(`^\s*import\s*"([^"]*)"`)

// need gnTarget,
// args = mergeFeatureArgs
// importedFiles = findMojomImports
type mojomTarget struct {
	imports     []string
	args        []string
	rootDir     string
	outDir      string
	corpus      string
	buildConfig string
	hashMap     *fileHashMap
	target      gnTarget
	ctx         context.Context
}

// newMojomTarget initializes a new mojomTarget struct.
func newMojomTarget(ctx context.Context, target gnTarget, targetName string, hashMap *fileHashMap, rootDir, outDir, corpus, buildConfig string) *mojomTarget {
	m := &mojomTarget{}
	m.ctx = ctx
	m.rootDir = rootDir
	m.outDir = outDir
	m.target = target
	m.corpus = corpus
	m.buildConfig = buildConfig
	m.hashMap = hashMap
	m.args = mergeFeatureArgs(targetName, target)
	m.imports = m.findMojomImports()

	return m
}

// findMojomImports finds the direct imports of a Mojom target.
//
// We do this by using a quick and dirty regex to extract files that are
// actually imported, rather than using the gn dependency structure. A Mojom
// file is allowed to import any file it transitively depends on, which usually
// includes way more files than it actually includes.
//
// Args:
// 	gn_target: The GN target for the file to analyse.
func (m mojomTarget) findMojomImports() []string {
	targetArgs := m.target["args"]
	args := targetArgs.([]string)
	var importPaths []string

	for i := 0; i < len(args)-1; i++ {
		if args[i] == "-I" {
			importPaths = append(importPaths, filepath.Join(m.rootDir, m.outDir, args[i+1]))
		}
	}

	imports := stringset.New(0)
	sources := m.target["sources"].([]string)
	for _, src := range sources {
		p := filepath.Join(m.rootDir, m.outDir, convertGnPath(m.ctx, src, m.outDir))
		imports.AddAll(findImports(m.ctx, mojomImportRe, p, importPaths))
	}

	return imports.ToSlice()
}

func (m mojomTarget) getUnit() *apb.CompilationUnit {
	unitProto := &apb.CompilationUnit{}
	var sourceFiles []string

	sources := m.target["sources"].([]string)
	for _, src := range sources {
		sourceFiles = append(sourceFiles, convertPathToForwardSlashes(convertGnPath(m.ctx, src, m.outDir)))
	}
	unitProto.SourceFile = append(unitProto.SourceFile, sourceFiles...)

	// gn produces an unsubstituted {{response_file_name}} for filelist. We
	// can't work with this, so we remove it and add the source files as a
	// positional argument instead.
	args := m.target["args"].([]string)
	for _, arg := range args {
		if !strings.HasPrefix(arg, "--filelist=") {
			unitProto.Argument = append(unitProto.Argument, arg)
		}
	}
	unitProto.Argument = append(unitProto.Argument, sourceFiles...)

	unitProto.VName.Corpus = m.corpus
	unitProto.VName.Language = "mojom"
	if m.buildConfig != "" {
		injectUnitBuildDetails(m.ctx, unitProto, m.buildConfig)
	}

	// Files in a module might import other files in the same module. Don't
	// include the file twice if so.
	var importedFiles []string
	imports := m.target["imported_files"].([]string)
	for _, imp := range imports {
		p, err := filepath.Rel(convertPathToForwardSlashes(imp), filepath.Join(m.rootDir, m.outDir))
		if err != nil {
			log.Fatal("can't convert")
		}
		srcSet := stringset.NewFromSlice(sourceFiles...)
		if !srcSet.Has(p) {
			importedFiles = append(importedFiles, p)
		}
	}

	for _, requiredFile := range append(sourceFiles, importedFiles...) {
		p := filepath.Clean(filepath.Join(m.rootDir, m.outDir, requiredFile))
		// We don't want to fail completely if the file doesn't exist.
		if _, ok := m.hashMap.Filehash(p); !ok {
			fmt.Printf("missing from filehashes %s\n", p)
			continue
		}

		requiredInput := &apb.CompilationUnit_FileInput{}
		requiredInput.GetVName().Corpus = m.corpus
		requiredInput.GetVName().Path = convertPathToForwardSlashes(normalizePath(m.outDir, requiredFile))
		requiredInput.GetInfo().Path = convertPathToForwardSlashes(requiredFile)

		h, ok := m.hashMap.Filehash(p)
		if !ok {
			panic(fmt.Sprintf("file %s was not found", p))
		}
		requiredInput.GetInfo().Digest = h

		unitProto.RequiredInput = append(unitProto.GetRequiredInput(), requiredInput)
	}

	return unitProto
}

func (m mojomTarget) getFiles() []string {
	var dataFiles []string
	srcs := m.target["sources"].([]string)
	for _, src := range srcs {
		dataFiles = append(dataFiles, filepath.Join(m.rootDir, m.outDir, convertGnPath(m.ctx, src, m.outDir)))
	}
	return dataFiles
}

func mojomTargetProcessor(ip *indexPack, t *gnTargetInfo) (*processedTarget, error) {
	if !isMojomTarget(t) {
		return nil, errNotSupported
	}

	m := newMojomTarget(ip.ctx, t.target, t.targetName, ip.hashMaps, ip.rootPath, ip.outDir, ip.corpus, ip.buildConfig)
	return &processedTarget{m.getUnit(), m.getFiles()}, nil
}

// IsMojomTarget checks if a GN target is a Mojom target.
//
// Note that there are multiple GN targets for each Mojom build rule, due to
// how the mojom.gni rules are defined. We pick a single canonical one out of
// this set, namely the __generator target, which generates the standard C++
// bindings.
func isMojomTarget(t *gnTargetInfo) bool {
	if !strings.HasSuffix(t.targetName, "__generator") {
		return false
	}

	if s, ok := t.target["script"]; !ok {
		return false
	} else if script := s.(string); !strings.HasSuffix(script, "/mojom_bindings_generator.py") {
		return false
	}

	args, ok := t.target["args"]
	if !ok {
		return false
	}

	argsList := args.([]string)
	argsSet := stringset.NewFromSlice(argsList...)
	if !argsSet.Has("generate") || argsSet.Has("--variant") ||
		argsSet.Has("--generate_non_variant_code") || argsSet.Has("--generate_message_ids") {
		return false
	}

	// For now we don't support xrefs for languages other than C++, so
	// the mojom analyzer only bothers with the C++ output.
	argsCpp := false
	for i := 0; i < len(argsList)-1; i++ {
		if argsList[i] == "-g" && argsList[i+1] == "c++" {
			argsCpp = true
			break
		}
	}

	if !argsCpp {
		return false
	}

	// TODO(crbug.com/1057746): Fix cross reference support for auto-generated files.
	srcs := t.target["sources"].([]string)
	for _, src := range srcs {
		if strings.HasPrefix(src, "//out") {
			return false
		}
	}

	return true
}

// mergeFeatureArgs returns a combined list of args from the Mojom target targetName,
// stored in gnTargetsDict, and args from a parser target based on targetName.
//
// The Mojom toolchain works in two phases, first parsing the file with one tool
// which dumps the AST, then feeding the AST into the bindings generator. The
// Kythe indexer, however, works in one phase, and hence needs some arguments
// from each of these tools. In particular, definitions gated on disabled
// features are removed from the AST directly by the parser tool.
//
// Args:
//   gnTargetsDict: The full parsed JSON dict containing 'gn desc' output for
//     the whole compile.
//   targetName: The name of the Mojom generator target to merge args into.
func mergeFeatureArgs(targetName string, gnTargetsDict interface{}) []string {
	var featureArgs []string
	dict := gnTargetsDict.(map[string]interface{})

	parserTarget := targetName[:len(targetName)-len("__generator")] + "__parser"
	parserTargetDict := dict[parserTarget].(map[string][]string)
	parserTargetArgs := parserTargetDict["args"]

	for i := 0; i < len(parserTargetArgs)-1; i++ {
		if parserTargetArgs[i] == "--enable_feature" {
			featureArgs = append(featureArgs, parserTargetArgs[i:i+2]...)
		}
	}

	t := dict[targetName].(map[string][]string)
	return append(t["args"], featureArgs...)
}
