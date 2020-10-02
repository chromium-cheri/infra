package main

import (
	"context"
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/proto"
	apb "kythe.io/kythe/proto/analysis_go_proto"
	bpb "kythe.io/kythe/proto/buildinfo_go_proto"
	spb "kythe.io/kythe/proto/storage_go_proto"
)

// A list of path prefixes to external corpsus names, used by kythe/grimoire
// to find external headers.
var externalCorpora = map[string]string{
	"src/third_party/depot_tools/win_toolchain": "winsdk",
	"src/build/linux/debian_sid_amd64-sysroot":  "debian_amd64",
}

// Substrings of arguments that should be removed from compile commands on Windows.
var unwantedArgSubstringsWin = []string{
	// These Skia header path defines throw errors in the Windows indexer for
	// some reason.
	"-DSK_USER_CONFIG_HEADER",
	"-DSK_GPU_WORKAROUNDS_HEADER",
}

// Contains returns true if string x is in the slice a and false if it is not.
func Contains(a []string, x string) bool {
	for _, n := range a {
		if x == n {
			return true
		}
	}
	return false
}

// RemoveFilepathsFiles removes all .filepaths files within the specified root dir.
func RemoveFilepathsFiles(ctx context.Context, root string) {
	root, err := filepath.Abs(root)
	if err != nil {
		logging.Errorf(ctx, "Cannot convert root directory path %s to an absolute path", root)
	}

	r, err := os.Open(root)
	if err != nil {
		logging.Errorf(ctx, "Cannot open root directory %s", root)
	}
	defer r.Close()

	files, err := r.Readdir(-1)
	if err != nil {
		logging.Errorf(ctx, "Cannot read directory %s", r.Name)
	}

	for _, f := range files {
		if f.Mode().IsRegular() && filepath.Ext(f.Name()) == ".filepaths" {
			os.Remove(f.Name())
		}
	}
}

// ReadFile reads the file at path and returns its content in bytes.
func ReadFile(ctx context.Context, pth string) []byte {
	file, err := os.Open(pth)
	if err != nil {
		logging.Errorf(ctx, "Cannot open file %s", pth)
	}
	defer file.Close()

	bytes, _ := ioutil.ReadAll(file)
	if err != nil {
		logging.Errorf(ctx, "Cannot read file %s", pth)
	}
	return bytes
}

// ConvertGnPath converts GN paths into output-directory-relative paths.
//
// gnPath begins with a //, which represents the root of the repository.
// The expectation is that outDir always contains src/.
func ConvertGnPath(ctx context.Context, gnPath, outDir string) string {
	if !strings.HasPrefix(outDir, "src") {
		panic("Directory does not start with src")
	}

	paths := strings.Split(gnPath[2:], "/")
	paths = append([]string{"src"}, paths...)
	s, err := filepath.Rel(path.Join(paths...), outDir)
	if err != nil {
		logging.Errorf(ctx, "Cannot convert path %v to a relative path", paths)
	}
	return s
}

// ConvertPathToForwardSlashes converts a path to use forward slashes.
func ConvertPathToForwardSlashes(pth string) string {
	if runtime.GOOS == "windows" {
		return strings.ReplaceAll(pth, "\\", "/")
	}
	return pth
}

// NormalizePath returns a cleaned path join of dir and pth.
func NormalizePath(dir, pth string) string {
	return path.Clean(filepath.Join(dir, pth))
}

// injectUnitBuildDetails adds BuildDetail information from buildConfig into unitProto.
func injectUnitBuildDetails(ctx context.Context, unitProto *apb.CompilationUnit, buildConfig string) {
	// If there is already BuildDetails, we need to reuse it.
	for _, anyDetails := range unitProto.GetDetails() {
		if anyDetails.GetTypeUrl() == "kythe.io/proto/kythe.proto.BuildDetails" {
			buildDetails := &bpb.BuildDetails{}
			if err := proto.Unmarshal(anyDetails.GetValue(), buildDetails); err != nil {
				logging.Errorf(ctx, "Failed to parse unit details: %v", err)
			}
			buildDetails.BuildConfig = buildConfig
			any, err := ptypes.MarshalAny(buildDetails)
			if err != nil {
				logging.Errorf(ctx, "Failed to pack Any details: %v", err)
			}
			any.TypeUrl = "kythe.io/proto"
			return
		}
	}

	// BuildDetails wasn't found, create a new one.
	details := &bpb.BuildDetails{}
	details.BuildConfig = buildConfig

	any, err := ptypes.MarshalAny(details)
	if err != nil {
		logging.Errorf(ctx, "Failed to pack Any details: %v", err)
	}
	any.TypeUrl = "kythe.io/proto"

	unitProto.Details = append(unitProto.Details, any)
}

// FindImports looks for all import statements and returns absolute path
// to all imported files.
//
// Args:
//   regex: compiled regex that matches import statement. It can have only
//   one group which yields import filename
//   filepath: path to file that will be inspected, absolute path
//   importPaths: list of import directories, should be absolute path
//
// Returns:
//   set containing all imports
//
// For example, if content of .proto file is following:
// import "foo.proto"
// import weak "bar.proto"
//
// and working directory is "/tmp" and regex is protoImportRe
// this function will return set("/tmp/foo.proto", "/tmp/bar.proto").
func FindImports(ctx context.Context, regex *regexp.Regexp, filepath string, importPaths []string) []string {
	var imports []string
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		logging.Warningf(ctx, "File %s does not exist, returning empty import set", filepath)
		return imports
	}

	contents, err := ioutil.ReadFile(filepath)
	if err != nil {
		logging.Errorf(ctx, "Cannot read file %s", filepath)
	}

	found := false
	for _, imp := range regex.FindAllString(string(contents), -1) {
		for _, importPath := range importPaths {
			path := path.Join(importPath, imp)
			if _, err := os.Stat(path); err == nil {
				found = true
				break
			}
		}
		if !found {
			logging.Infof(ctx, "Could not find import %s for file %s", imp, filepath)
			logging.Infof(ctx, "%v", importPaths)
		}
	}
	return imports
}

// SetVnameForFile returns the appropriate VName for filepath.
//
// Specifically, this checks if the file should be put in a special corpus
// (e.g. the one for the Windows SDK), and if so overrides defaultCorpus
// and moves the windows path to root.
func SetVnameForFile(ctx context.Context, vnameProto *spb.VName, filepath, defaultCorpus string) {
	if strings.Contains(filepath, "\\") {
		panic("Filepath contains \\")
	}

	vnameProto.Corpus = defaultCorpus
	vnameProto.Path = filepath
	for prefix, corpus := range externalCorpora {
		if strings.HasPrefix(filepath, prefix+"/") {
			vnameProto.Path = filepath[len(prefix)+1:]
			vnameProto.Root = prefix
			vnameProto.Corpus = corpus
			break
		}
	}
}

// CorpusForFile returns the appropriate corpus name for filepath.
//
// Specifically, this checks if the file should be put in a special corpus
// (e.g. the one for the Windows SDK). If not, returns defaultCorpus.
func CorpusForFile(ctx context.Context, filepath, defaultCorpus string) string {
	if strings.Contains(filepath, "\\") {
		panic("Filepath contains \\")
	}

	for prefix, corpus := range externalCorpora {
		if strings.HasPrefix(filepath, prefix) {
			return corpus
		}
	}
	return defaultCorpus
}

// IsUnwantedWinArg checks if a given arg should be removed for
// compatability with the Windows indexer.
func IsUnwantedWinArg(arg string) bool {
	for _, substr := range unwantedArgSubstringsWin {
		if strings.Contains(arg, substr) {
			return true
		}
	}
	return false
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
