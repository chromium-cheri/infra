package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"strings"

	kpb "infra/cmd/package_index/kythe/proto"

	"go.chromium.org/luci/common/data/stringset"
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
	targetName  string
	target      map[string]interface{}
	hashMap     *FileHashMap
	ctx         context.Context
}

// newMojomTarget initializes a new mojomTarget struct.
func newMojomTarget(ctx context.Context, gnTargetDict map[string]interface{}, targetName string, hashMap *FileHashMap, rootDir, outDir, corpus, buildConfig string) *mojomTarget {
	m := &mojomTarget{
		ctx:         ctx,
		targetName:  targetName,
		rootDir:     rootDir,
		outDir:      outDir,
		corpus:      corpus,
		buildConfig: buildConfig,
		hashMap:     hashMap,
	}
	m.target = gnTargetDict[m.targetName].(map[string]interface{})
	m.args = m.mergeFeatureArgs(gnTargetDict)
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
func (m *mojomTarget) findMojomImports() []string {
	var importPaths []string
	var args []string
	for _, arg := range m.target["args"].([]interface{}) {
		args = append(args, arg.(string))
	}

	for i := 0; i < len(args)-1; i++ {
		if args[i] == "-I" {
			imp, err := filepath.Abs(filepath.Join(m.rootDir, m.outDir, args[i+1]))
			if err != nil {
				panic(err)
			}
			importPaths = append(importPaths, imp)
		}
	}

	imports := stringset.New(0)

	for _, src := range m.target["sources"].([]interface{}) {
		gn, err := convertGnPath(m.ctx, src.(string), m.outDir)
		if err != nil {
			panic(err)
		}
		p := filepath.Join(m.rootDir, m.outDir, gn)

		imports.AddAll(findImports(m.ctx, mojomImportRe, p, importPaths))
	}

	return imports.ToSlice()
}

func (m *mojomTarget) getUnit() *kpb.CompilationUnit {
	unitProto := &kpb.CompilationUnit{}
	var sourceFiles []string

	for _, src := range m.target["sources"].([]interface{}) {
		gn, err := convertGnPath(m.ctx, src.(string), m.outDir)
		if err != nil {
			panic(err)
		}
		sourceFiles = append(sourceFiles, convertPathToForwardSlashes(gn))
	}
	unitProto.SourceFile = append(unitProto.SourceFile, sourceFiles...)

	// gn produces an unsubstituted {{response_file_name}} for filelist. We
	// can't work with this, so we remove it and add the source files as a
	// positional argument instead.
	for _, arg := range m.target["args"].([]interface{}) {
		if !strings.HasPrefix(arg.(string), "--filelist=") {
			unitProto.Argument = append(unitProto.Argument, arg.(string))
		}
	}
	unitProto.Argument = append(unitProto.Argument, sourceFiles...)
	unitProto.VName = &kpb.VName{Corpus: m.corpus, Language: "mojom"}
	if m.buildConfig != "" {
		injectUnitBuildDetails(m.ctx, unitProto, m.buildConfig)
	}

	// Files in a module might import other files in the same module. Don't
	// include the file twice if so.
	var importedFiles []string
	for _, imp := range m.imports {
		p, err := filepath.Rel(filepath.Join(m.rootDir, m.outDir), convertPathToForwardSlashes(imp))
		if err != nil {
			log.Fatal("can't convert")
		}
		srcSet := stringset.NewFromSlice(sourceFiles...)
		if !srcSet.Has(p) {
			importedFiles = append(importedFiles, p)
		}
	}

	for _, requiredFile := range append(sourceFiles, importedFiles...) {
		p, err := filepath.Abs(filepath.Join(m.rootDir, m.outDir, requiredFile))
		if err != nil {
			panic(err)
		}
		// We don't want to fail completely if the file doesn't exist.
		if _, ok := m.hashMap.Filehash(p); !ok {
			//fmt.Printf("missing from filehashes %s\n", p)//tODO REMOVE COMMENT
			continue
		}

		h, ok := m.hashMap.Filehash(p)
		if !ok {
			panic(fmt.Sprintf("file %s was not found", p))
		}

		requiredInput := &kpb.CompilationUnit_FileInput{
			VName: &kpb.VName{
				Corpus: m.corpus,
				Path:   convertPathToForwardSlashes(normalizePath(m.outDir, requiredFile)),
			},
			Info: &kpb.FileInfo{
				Digest: h,
				Path:   convertPathToForwardSlashes(requiredFile),
			},
		}

		unitProto.RequiredInput = append(unitProto.GetRequiredInput(), requiredInput)
	}

	return unitProto
}

func (m *mojomTarget) getFiles() []string {
	var dataFiles []string
	for _, src := range m.target["sources"].([]interface{}) {
		gn, err := convertGnPath(m.ctx, src.(string), m.outDir)
		if err != nil {
			panic(err)
		}
		dataFiles = append(dataFiles, filepath.Join(m.rootDir, m.outDir, gn))
	}
	return dataFiles
}

func mojomTargetProcessor(ip *indexPack, t *gnTargetInfo) (*processedTarget, error) {
	if !isMojomTarget(t) {
		return nil, errNotSupported
	}

	// needs extra __generator/__parser target
	m := newMojomTarget(ip.ctx, gnTargetsMap, t.targetName, ip.hashMaps, ip.rootPath, ip.outDir, ip.corpus, ip.buildConfig)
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

	argsList := args.([]interface{})
	var argsListString []string
	for _, a := range argsList {
		as := a.(string)
		argsListString = append(argsListString, as)
	}
	argsSet := stringset.NewFromSlice(argsListString...)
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
	srcs := t.target["sources"].([]interface{})
	for _, src := range srcs {
		s := src.(string)
		if strings.HasPrefix(s, "//out") {
			return false
		}
	}

	return true
}

// mergeFeatureArgs returns a combined list of args from the Mojom target targetName,
// stored in gnTargetsMap, and args from a parser target based on targetName.
//
// The Mojom toolchain works in two phases, first parsing the file with one tool
// which dumps the AST, then feeding the AST into the bindings generator. The
// Kythe indexer, however, works in one phase, and hence needs some arguments
// from each of these tools. In particular, definitions gated on disabled
// features are removed from the AST directly by the parser tool.
//
// Args:
//   gnTargetDict: The full parsed JSON dict containing 'gn desc' output for
//     the whole compile.
//   targetName: The name of the Mojom generator target to merge args into.
func (m *mojomTarget) mergeFeatureArgs(gnTargetDict map[string]interface{}) []string {
	var featureArgs []string

	parserTarget := m.targetName[:len(m.targetName)-len("__generator")] + "__parser"
	parserTargetDict := gnTargetDict[parserTarget].(map[string]interface{})

	var parserTargetArgs []string
	for _, arg := range parserTargetDict["args"].([]interface{}) {
		parserTargetArgs = append(parserTargetArgs, arg.(string))
	}

	for i := 0; i < len(parserTargetArgs)-1; i++ {
		if parserTargetArgs[i] == "--enable_feature" {
			featureArgs = append(featureArgs, parserTargetArgs[i:i+2]...)
		}
	}

	target := gnTargetDict[m.targetName].(map[string]interface{})
	var targetArgs []string
	for _, arg := range target["args"].([]interface{}) {
		targetArgs = append(targetArgs, arg.(string))
	}
	return append(targetArgs, featureArgs...)
}
