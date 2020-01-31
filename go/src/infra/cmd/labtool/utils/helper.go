package utils

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/tabwriter"
	"time"

	"go.chromium.org/chromiumos/infra/proto/go/asset"

	fleet "infra/appengine/cros/lab_inventory/api/v1"
)

// Format for all timestamps handled by loabtools
var TimeFormat = "2006-01-02-15:04:05"

// LogStats to report statistics of any given run
type LogStats struct {
	Fpath        string
	Rpath        string
	Tstamp       time.Time
	Entries      int
	Assets       int
	Locations    int
	Successes    int
	Failures     int
	FailedAssets []*fleet.AssetResult
}

type LogStatsList []*LogStats

// LogStats sort functions
func (l LogStatsList) Less(i, j int) bool { return l[i].Tstamp.After(l[j].Tstamp) }
func (l LogStatsList) Swap(i, j int)      { l[i], l[j] = l[j], l[i] }
func (l LogStatsList) Len() int           { return len(l) }

var logFileExp = regexp.MustCompile(`[\d]{4}(-[\d]{1,2}){3}(:[\d]{1,2}){2}-log$`)
var resFileExp = regexp.MustCompile(`[\d]{4}(-[\d]{1,2}){3}(:[\d]{1,2}){2}-res$`)

func populateStatistics(lPath, rPath string, tStamp time.Time) (*LogStats, error) {
	//TODO: Add counting Success, Failure and Move rates
	stats := &LogStats{}
	count := 0
	uAssets := make(map[string]*fleet.AssetResult)
	uRes := make(map[string]bool)
	uLocations := make(map[string]bool)
	f, err := os.Open(lPath)
	r := csv.NewReader(f)
	recs, err := r.ReadAll()
	if err == nil {
		// Read the log file and update stats
		for _, i := range recs {
			a, _ := StringListToAsset(i)
			uAssets[a.GetId()] = &fleet.AssetResult{
				Asset: a,
			}
			uLocations[strings.Join(i[3:], "")] = true
			count = count + 1
		}
	} else {
		fmt.Println(err.Error())
	}
	f.Close()
	f, err = os.Open(rPath)
	r = csv.NewReader(f)
	recs, err = r.ReadAll()
	if err == nil {
		// Read the results file and update stats
		for _, i := range recs {
			if i[0] == "Success" {
				uRes[i[1]] = true
			} else {
				uAssets[i[1]].ErrorMsg = i[len(i)-1]
				uRes[i[1]] = false
			}
		}
	} else {
		fmt.Println(err.Error())
	}
	f.Close()
	for id, res := range uRes {
		if res {
			stats.Successes = stats.Successes + 1
		} else {
			stats.FailedAssets = append(stats.FailedAssets, uAssets[id])
			stats.Failures = stats.Failures + 1
		}
	}
	stats.Rpath = rPath
	stats.Fpath = lPath
	stats.Entries = count
	stats.Tstamp = tStamp
	stats.Assets = len(uAssets)
	stats.Locations = len(uLocations)
	return stats, err
}

// List the logs and return the stats for each of the audit runs
func ListLogs(dir string) (logs LogStatsList, err error) {
	if _, err := os.Stat(dir); err != nil {
		return nil, err
	}
	res := []*LogStats{}
	err = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if logFileExp.MatchString(info.Name()) {
			tString := strings.Trim(info.Name(), "-log")
			rPath := filepath.Join(dir, tString+"-res")
			lPath := filepath.Join(dir, info.Name())
			if _, err := os.Stat(rPath); err == nil {
				tStamp, err := time.Parse(TimeFormat, tString)
				stats, err := populateStatistics(lPath, rPath, tStamp)
				if err == nil {
					res = append(res, stats)
				}
			} else {
				return err
			}
		}
		return err
	})
	return res, err
}

// Converts asset to a String array. Useful for writing csv entries
func AssetToStringList(a *asset.ChopsAsset) []string {
	if a == nil {
		return nil
	}
	return []string{
		a.GetId(),
		asset.ChopsAsset_State_name[int32(a.GetState())],
		a.GetLocation().GetLab(),
		a.GetLocation().GetAisle(),
		a.GetLocation().GetRow(),
		a.GetLocation().GetRack(),
		a.GetLocation().GetShelf(),
		a.GetLocation().GetPosition(),
		a.GetLocation().GetZone(),
	}

}

// Converts String array of size 9 to Asset object
func StringListToAsset(csv []string) (a *asset.ChopsAsset, err error) {
	if len(csv) != 9 {
		//TODO: Add error obj creation here
		return nil, nil
	}
	return &asset.ChopsAsset{
		Id:    csv[0],
		State: asset.ChopsAsset_State(asset.ChopsAsset_State_value[csv[1]]),
		Location: &asset.Location{
			Lab:      csv[2],
			Aisle:    csv[3],
			Row:      csv[4],
			Rack:     csv[5],
			Shelf:    csv[6],
			Position: csv[7],
			Zone:     csv[8],
		},
	}, nil
}

func GetAssetsInOrder(fName string) ([]*asset.ChopsAsset, error) {
	f, err := os.Open(fName)
	if err == nil {
		r := csv.NewReader(f)
		recs, err := r.ReadAll()
		list := []*asset.ChopsAsset{}
		for _, i := range recs {
			a, _ := StringListToAsset(i)
			list = append(list, a)
		}
		return list, err
	} else {
		fmt.Println(err.Error())
	}
	return nil, err
}

func PrintLogStatsAndResult(l *LogStats, index int) {
	fmt.Println("\n")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	fmt.Fprintln(w, "Index\t\tTime\t\tAssets Scanned\tUnique Assets\tUnique Locations\tUpdated Assets\tFailedAssets\t")
	ts := l.Tstamp.Format(TimeFormat)
	out := fmt.Sprintf("%d\t\t%s\t\t%d\t%d\t%d\t%d\t%d\t", index, ts, l.Entries, l.Assets, l.Locations, l.Successes, l.Failures)
	fmt.Fprintln(w, out)
	fmt.Fprintln(w, "\n")

	fmt.Fprintln(w, "Asset Tag\t\tState\t\tLocation\t\tError")
	for _, ast := range l.FailedAssets {
		id := ast.Asset.GetId()
		state := asset.ChopsAsset_State_name[int32(ast.Asset.GetState())]
		loc := ast.Asset.GetLocation()
		errMsg := ast.ErrorMsg
		out = fmt.Sprintf("%s\t\t%s\t\t%s\t\t%s", id, state, loc, errMsg)
		fmt.Fprintln(w, out)
	}
	w.Flush()
}

func PrintLogStats(l LogStatsList, limit int) {
	fmt.Println("\n")
	if len(l) > limit && limit > 0 {
		l = l[:limit]
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	fmt.Fprintln(w, "Index\t\tTime\t\tAssets Scanned\tUnique Assets\tUnique Locations\tUpdated Assets\tFailedAssets\t")
	for i, log := range l {
		ts := log.Tstamp.Format(TimeFormat)
		out := fmt.Sprintf("%d\t\t%s\t\t%d\t%d\t%d\t%d\t%d\t", i, ts, log.Entries, log.Assets, log.Locations, log.Successes, log.Failures)
		fmt.Fprintln(w, out)
	}
	w.Flush()
}
