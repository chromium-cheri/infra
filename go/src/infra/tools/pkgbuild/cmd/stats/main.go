package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"infra/libs/cipkg"
)

type ProgramFlags struct {
	storageDir string
	statsDir   string
}

var programArgs ProgramFlags

func init() {
	const (
		defaultStorage = "defaultStorage"
		defaultStats   = "defaultStats"
		storageUsage   = "path to directory containing <pkgname>/derivation.json files."
		statsUsage     = "path to directory containing <pkgname>.json files."
	)
	flag.StringVar(&programArgs.storageDir, "storage-dir", defaultStorage, storageUsage)
	flag.StringVar(&programArgs.statsDir, "stats-dir", defaultStats, statsUsage)
}

func main() {
	// TODO: clean this up - flagset subcommands (print graph w/ options to show build time)
	flag.Parse()
	g := ConstructGraph(GetGraphData(programArgs.storageDir, programArgs.statsDir))
	fmt.Println(LongestPathDetails(g.LongestPathForAll(), g))
}

func GetGraphData(storageDir string, statsDir string) *GraphData {
	derivs, err := getDerivations(storageDir)
	if err != nil {
		panic(err)
	}

	times, err := getBuildTimes(statsDir)
	if err != nil {
		panic(err)
	}

	return &GraphData{derivs, times}
}

func getDerivations(storageDir string) (map[string][]string, error) {
	pkgEntries, err := os.ReadDir(storageDir)
	if err != nil {
		return nil, err
	}

	derivations := make(map[string][]string)

	for _, pkgEntry := range pkgEntries {
		pkgName := pkgEntry.Name()

		// Skip lock files and temp working directory
		if !pkgEntry.IsDir() || pkgName == "temp" {
			continue
		}

		var deriv cipkg.Derivation
		deriv, err = decodeFile(filepath.Join(storageDir, pkgName, "derivation.json"), deriv)
		if err != nil {
			return nil, err
		}

		derivations[pkgName] = deriv.Inputs
	}

	return derivations, nil
}

// Reflects the <pkgname>.json timing stats files created by pkgbuild.
type OptStats struct {
	BuildTimeSeconds float64
	ResultSHA256     string
}

func getBuildTimes(statsDir string) (map[string]float64, error) {
	statsEntries, err := os.ReadDir(statsDir)
	if err != nil {
		return nil, err
	}

	buildtimes := make(map[string]float64)

	for _, statsFile := range statsEntries {
		// Ignore temporary non-json files
		if !strings.HasSuffix(statsFile.Name(), ".json") {
			continue
		}

		var stats OptStats
		stats, err = decodeFile(filepath.Join(statsDir, statsFile.Name()), stats)
		if err != nil {
			return nil, err
		}

		pkgName := strings.ReplaceAll(statsFile.Name(), ".json", "")
		buildtimes[pkgName] = stats.BuildTimeSeconds
	}

	return buildtimes, nil
}

// Open a json file given a path and decode it into the given type.
//
// E.g. Given `decoded` of type OptStats, this function would be able to
// decode a json file containing the following:
//
//	{
//		"buildTimeSeconds": 999,
//		"resultSHA256": "ABC"
//	}
func decodeFile[T any](path string, decoded T) (T, error) {
	nilRet := *new(T)

	// Open and decode the package derivation file into a matching type.
	file, err := os.Open(path)
	if err != nil {
		return nilRet, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&decoded)
	if err != nil {
		return nilRet, err
	}

	return decoded, nil
}

// Produce a more readable string showing longest path details.
func LongestPathDetails(lp *LongestPath, g *Graph) string {
	var sb strings.Builder
	sb.Write([]byte(fmt.Sprintf("Longest Total Build Time (secs): %v\n", lp.TotalTime)))

	sb.Write([]byte(fmt.Sprintf("Taking the following route:\n")))
	for i, pkgName := range lp.Path {
		sb.Write([]byte(fmt.Sprintf("\t%v. (%v) %v\n", i+1, g.GetNode(pkgName).BuildTime, pkgName)))
	}

	return sb.String()
}
