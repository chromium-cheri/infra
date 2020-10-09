package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	kpb "infra/cmd/package_index/kythe/proto"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/data/stringset"
)

type clangUnit struct {
	Directory string `json:"directory"`
	Command   string `json:"command"`
	File      string `json:"file"`
}

type clangProcessInfo struct {
	unit        clangUnit
	filepathsFn string
}

func (ip indexPack) parseCompDb(clangProcessChannel chan<- *clangProcessInfo, dataFileChannel chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	// Parse JSON
	var entries []clangUnit
	dat, err := ioutil.ReadFile(ip.compDbPath)
	if err != nil {
		panic(err)
	}
	json.Unmarshal(dat, &entries)

	// Keeps track of the '*.filepaths' files already processed.
	filepathsSet := stringset.New(55000) // little bigger than size of compdb entries

	//fmt.Println("len", len(entries))
	for i, entry := range entries {
		if i == 53330 {
			fmt.Println("should be done")
		} else if i%1000 == 0 {
			fmt.Println("at ", i)
			fmt.Println("size dataFileChannel", len(dataFileChannel))
		}
		filepathsFn := filepath.Join(entry.Directory, entry.File+".filepaths")

		// We don't want to fail if one of the filepaths doesn't exist. However we
		// keep track of it.
		if _, err := os.Stat(filepathsFn); os.IsNotExist(err) {
			//fmt.Printf("Missing %s\n", filepathsFn) // TODO REMOVE COMMMENT
			continue
		}

		// For some reason, the compilation database contains the same targets more
		// than once. However we have just one file containing the file paths of
		// the involved files. So we can skip this entry if we already processed
		// it.
		if filepathsSet.Has(filepathsFn) {
			continue
		} else {
			filepathsSet.Add(filepathsFn)
		}

		// send to addClangUnitFile
		clangProcessChannel <- &clangProcessInfo{entry, filepathsFn}

		//clangFilepathChannel <- filepathsFn
		file, err := os.Open(filepathsFn)
		if err != nil {
			log.Fatal(err)
		}

		// Each line in the '*.filepaths' file references the path to a source
		// file involved in the compilation.
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			fname := filepath.Join(entry.Directory,
				strings.ReplaceAll(strings.TrimSpace(scanner.Text()), "//", "/"))

			// We should not package builtin clang header files, see
			// crbug.com/513826
			if strings.Contains(fname, "third_party/llvm-build") {
				continue
			}

			//fmt.Println("sending to dataFileChannel1")
			dataFileChannel <- fname

			// .pb.h.meta file is required for CC/PB cross references
			if _, err := os.Stat(filepath.Join(fname + ".meta")); err == nil && strings.HasSuffix(fname, ".pb.h") {
				dataFileChannel <- fname + ".meta"
			}
		}

		if err = file.Close(); err != nil {
			log.Fatal(err)
		}
	}
	close(clangProcessChannel)
}

// processClangTarget adds a unit file based on the output of the clang translation_unit tool.
//
// Args:
//   filename: The relative path to the source file from the output directory.
//   directory: The output directory (e.g. src/out/Debug).
//   command: The command line used to run the compilation.
//   filepaths_file: Path to the .filepaths file for this compilation, which
//     contains a list of all the required dependency files.
//   corpus: The corpus to specify in the unit file.
//   build_config: The build config to specify in the unit file, if any.
func (ip indexPack) processClangTarget(clangProcessChannel <-chan *clangProcessInfo, unitProtoChannel chan<- *kpb.CompilationUnit, wg *sync.WaitGroup) {
	defer wg.Done()
	for clangInfo := range clangProcessChannel {
		// For each compilation unit, generate a CompilationUnit proto.
		unitProto := &kpb.CompilationUnit{}

		if ip.verbose {
			fmt.Printf("Generating Translation Unit data for %s\n", clangInfo.unit.File)
			fmt.Printf("Compile command: %s\n", clangInfo.unit.Command)
		}

		commandList := shellSplit(clangInfo.unit.Command)

		// On some platforms, the |command_list| starts with the goma executable,
		// followed by the path to the clang executable (either clang++ or
		// clang-cl.exe). We want the clang executable to be the first parameter.
		for i, cmd := range commandList {
			if strings.Contains(cmd, "clang") {
				// Shorten the list of commands such that it starts with the path to
				// the clang executable.
				commandList = commandList[i:]
				break
			}
		}

		// Extract the output file argument.
		var outputFile string
		for i, cmd := range commandList {
			if cmd == "-o" && i+1 < len(commandList) {
				outputFile = commandList[i+1]
				break
			} else if strings.HasPrefix(cmd, "/Fo") {
				// Handle the Windows case.
				outputFile = cmd[len("/Fo"):]
				break
			}
		}

		if outputFile == "" {
			fmt.Printf("No output file path found for %s\n", clangInfo.unit.File)
		}

		if strings.Contains(commandList[0], "clang-cl") {
			// Convert any args starting with -imsvc to use forward slashes, since
			// this is what Kythe expects.
			for i, cmd := range commandList {
				if strings.HasPrefix(cmd, "-imsvc") {
					commandList[i] = strings.ReplaceAll(cmd, "\\", "/")
				}
			}

			// HACK ALERT: Here we define header guards to prevent Kythe from using
			// the CUDA wrapper headers, which cause indexing errors.
			// The standard Kythe extractor dumps header search state to help the
			// indexer find the right headers, but we don't do that in this script.
			// The below lines work around it by excluding the CUDA headers entirely.
			commandList = append(commandList,
				"-D__CLANG_CUDA_WRAPPERS_NEW",
				"-D__CLANG_CUDA_WRAPPERS_COMPLEX",
				"-D__CLANG_CUDA_WRAPPERS_ALGORITHM",
			)

			// Remove any args that may cause errors with the Kythe indexer.
			var ln int
			for _, arg := range commandList {
				if isUnwantedWinArg(arg) {
					continue
				}
				commandList[ln] = arg
				ln++
			}
			commandList = commandList[:ln]
		}

		// This macro is used to guard Kythe-specific pragmas, so we must define it
		// for Kythe to see them. In particular the kythe_inline_metadata pragma we
		// insert into mojom generated files.
		commandList = append(commandList, "-DKYTHE_IS_RUNNING=1")

		file, err := os.Open(clangInfo.filepathsFn)
		if err != nil {
			log.Fatal(err)
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			fname := strings.TrimSpace(scanner.Text())
			// We should not package builtin clang header files, see
			// crbug.com/513826
			if strings.Contains(fname, "third_party/llvm-build") {
				continue
			}
			// The clang tool uses '//' to separate the system path where system
			// headers can be found from the relative path used in the #include
			// statement.
			if strings.Contains(fname, "//") {
				fname = strings.ReplaceAll(fname, "//", "/")
			}
			fnameFullpath := ip.addClangFile(fname, clangInfo.unit.Directory, unitProto)

			// .pb.h.meta file is required for CC/PB cross references
			if _, err := os.Stat(fnameFullpath + ".meta"); err == nil && strings.HasSuffix(fname, ".pb.h") {
				ip.addClangFile(fname+".meta", clangInfo.unit.Directory, unitProto)
			}
		}

		if err = file.Close(); err != nil {
			log.Fatal(err)
		}

		unitProto.SourceFile = append(unitProto.SourceFile, clangInfo.unit.File)
		unitProto.WorkingDirectory = convertPathToForwardSlashes(clangInfo.unit.Directory)
		unitProto.OutputKey = outputFile

		unitProto.VName = &kpb.VName{
			Corpus:   corpusForFile(ip.ctx, clangInfo.unit.File, ip.corpus),
			Language: "c++",
		}

		// Add the build config if specified.
		if ip.buildConfig != "" {
			details := &kpb.BuildDetails{
				BuildConfig: ip.buildConfig,
			}

			any, err := ptypes.MarshalAny(details)
			if err != nil {
				log.Fatalln("Failed to pack Any details:", err)
			}
			any.TypeUrl = "kythe.io/proto"

			unitProto.Details = append(unitProto.Details, any)
		}

		// Disable all warnings with -w so that the indexer can run successfully.
		// The job of the indexer is to index the code, not to verify it. Warnings
		// we actually care about should show up in the compile step.
		unitProto.Argument = append(unitProto.Argument, commandList...)
		unitProto.Argument = append(unitProto.Argument, "-w")

		unitProtoChannel <- unitProto
	}
}

// addClangFile adds required input to unit_proto and returns full path to file
// that was added. Used as a helper function in processClangTarget.
func (ip *indexPack) addClangFile(fname, dir string, unitProto *kpb.CompilationUnit) string {
	fnameFullpath, err := filepath.Abs(filepath.Join(dir, fname))
	if err != nil {
		panic(err)
	}

	if _, ok := ip.hashMaps.Filehash(fnameFullpath); !ok {
		//fmt.Printf("No information about required input file %s\n", fnameFullpath)
		return ""
	}

	// Handle absolute paths - when normalizing we assume paths are
	// relative to the output directory (e.g. src/out/Debug).
	if filepath.IsAbs(fname) {
		if fnameRel, err := filepath.Rel(dir, fname); err != nil {
			fname = fnameRel
		}
	}

	vname := &kpb.VName{}
	setVnameForFile(ip.ctx, vname, convertPathToForwardSlashes(normalizePath(ip.outDir, fname)), ip.corpus)

	hash, ok := ip.hashMaps.Filehash(fnameFullpath)
	if !ok {
		log.Fatal("hash not found")
	}

	requiredInput := &kpb.CompilationUnit_FileInput{
		VName: vname,
		Info: &kpb.FileInfo{
			Path:   convertPathToForwardSlashes(fname),
			Digest: hash,
		},
	}

	unitProto.RequiredInput = append(unitProto.GetRequiredInput(), requiredInput)

	return fnameFullpath
}
