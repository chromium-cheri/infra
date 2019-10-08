// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/luci/common/data/stringset"

	tricium "infra/tricium/api/v1"
)

const (
	category            = "Metrics"
	dateFormat          = "2006-01-02"
	dateMilestoneFormat = "2006-01-02T15:04:05"
	histogramEndTag     = "</histogram>"
	obsoleteStartTag    = "<obsolete"
	ownerStartTag       = "<owner"

	oneOwnerError = `[WARNING] It's a best practice to list multiple owners,
so that there's no single point of failure for communication:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Owners.`
	firstOwnerTeamError = `[WARNING] Please list an individual as the primary owner for this metric:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Owners.`
	noExpiryError = `[ERROR] Please specify an expiry condition for this histogram:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Histogram-Expiry.`
	badExpiryError = `[ERROR] Could not parse histogram expiry. Please format as YYYY-MM-DD or MXX:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Histogram-Expiry.`
	pastExpiryWarning = `[WARNING] This expiry date is in the past. Did you mean to set an expiry date in the future?`
	farExpiryWarning  = `[WARNING] It's a best practice to choose an expiry that is at most one year out:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Histogram-Expiry.`
	neverExpiryInfo = `[INFO] The expiry should only be set to \"never\" in rare cases.
Please double-check that this use of \"never\" is appropriate:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Histogram-Expiry.`
	neverExpiryError = `[ERROR] Histograms that never expire must have an XML comment describing why,
such as <!-- expires-never: \"heartbeat\" metric (internal: go/uma-heartbeats) -->:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Histogram-Expiry.`
	milestoneFailure = `[WARNING] Tricium failed to fetch milestone branch date.
Please double-check that this milestone is correct, because the tool is currently not able to check for you.`
	obsoleteDateError = `[WARNING] When marking a histogram as <obsolete>,
please document when the histogram was removed,
either as a date including a 2-digit month and 4-digit year,
or a milestone in MXX format.`
	removedHistogramError = `[ERROR]: Do not delete %s from histograms.xml. 
Instead, mark unused histograms as obsolete and annotate them with the date or milestone in the <obsolete> tag entry:
https://chromium.googlesource.com/chromium/src/+/HEAD/tools/metrics/histograms/README.md#Cleaning-Up-Histogram-Entries`

	// Messages: WIP
	unitsMicrosecondsWarning = `[WARNING] Histograms with units="microseconds" should explain
in their summary whether the metric should be reported for all users or only users with high-resolution clocks.
Note that reports from clients with low-resolution clocks (i.e. on Windows, ref. 
|TimeTicks::IsHighResolution()|) may cause the metric to have an abnormal distribution.`
	addedNamespaceWarning    = `[WARNING]: Are you sure you want to add the namespace %s to histograms.xml?`
	singleElementEnumWarning = `[WARNING]: Single-element histograms, on their own, should mention a 
comparison point histogram in their summary.`
	changeMilestoneExpiry = ` For expiry dates this far into the future, it is recommended that you use a date
rather than a milestone, as the date will be easier to reason about.`
)

var (
	// We need a pattern for matching the histogram start tag because
	// there are other tags that share the "histogram" prefix like "histogram-suffixes"
	histogramStartPattern     = regexp.MustCompile(`^<histogram(\s|>)`)
	neverExpiryCommentPattern = regexp.MustCompile(`^<!--\s?expires-never`)
	// Match date patterns of format YYYY-MM-DD
	expiryDatePattern      = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[1-2][0-9]|3[0-1])$`)
	expiryMilestonePattern = regexp.MustCompile(`^M([0-9]{2,3})$`)
	// Match years between 1970 and 2999
	obsoleteYearPattern = regexp.MustCompile(`19[7-9][0-9]|2([0-9]{3})`)
	// Match double-digit or spelled-out months
	obsoleteMonthPattern     = regexp.MustCompile(`([^0-9](0[1-9]|10|11|12)[^0-9])|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec`)
	obsoleteMilestonePattern = regexp.MustCompile(`M([0-9]{2,3})`)
	// Match valid summaries for histograms with units=microseconds
	microsecondsSummary = regexp.MustCompile(`all\suser|(high|low)(\s|-)resolution`)

	// Now is an alias for time.Now, can be overwritten by tests
	now              = time.Now
	getMilestoneDate = getMilestoneDateImpl
)

// Histogram contains all info about a UMA histogram
type Histogram struct {
	Name     string   `xml:"name,attr"`
	Enum     string   `xml:"enum,attr"`
	Units    string   `xml:"units,attr"`
	Expiry   string   `xml:"expires_after,attr"`
	Obsolete string   `xml:"obsolete"`
	Owners   []string `xml:"owner"`
	Summary  string   `xml:"summary"`
}

// Metadata contains metadata about histogram tags and required comments
type Metadata struct {
	HistogramLineNum      int
	OwnerLineNum          int
	ObsoleteLineNum       int
	HasNeverExpiryComment bool
	HistogramBytes        []byte
}

// Milestone contains the date of a particular milestone
type Milestone struct {
	Milestone int    `json:"mstone"`
	Date      string `json:"branch_point"`
}

// Milestones contains a list of milestones
type Milestones struct {
	Milestones []Milestone `json:"mstones"`
}

type changeMode int

const (
	// ADDED means a line was modified or added to a file
	ADDED changeMode = iota
	// REMOVED means a line was removed from a file
	REMOVED
)

type expiryDateType int

const (
	// REGULAR means the expiry date is formatted as YYYY-MM-DD
	REGULAR expiryDateType = iota
	// MILESTONE means the expiry date is in milestone format (M*)
	MILESTONE
)

func analyzeXMLFile(scanner *bufio.Scanner, inputPath string, tempDir string, filesChanged *diffsPerFile, singleEnums stringset.Set) []*tricium.Data_Comment {
	var allComments []*tricium.Data_Comment
	// Analyze added lines in file (if any)
	comments, addedHistograms, addedNamespaces, namespaceLineNums := analyzeChangedLines(scanner, inputPath, filesChanged.addedLines[inputPath], singleEnums, ADDED)
	allComments = append(allComments, comments...)
	// Analyze removed lines in file (if any)
	tempPath := filepath.Join(tempDir, inputPath)
	oldFile := openFileOrDie(tempPath)
	defer closeFileOrDie(oldFile)
	_, removedHistograms, removedNamespaces, _ := analyzeChangedLines(bufio.NewScanner(oldFile), tempPath, filesChanged.removedLines[inputPath], singleEnums, REMOVED)
	// Identify any removed histograms
	if comments = findRemovedHistograms(inputPath, addedHistograms, removedHistograms); comments != nil {
		allComments = append(allComments, comments...)
	}
	if comments = findAddedNamespaces(inputPath, addedNamespaces, removedNamespaces, namespaceLineNums); comments != nil {
		allComments = append(allComments, comments...)
	}
	return allComments
}

func analyzeChangedLines(scanner *bufio.Scanner, path string, linesChanged []int, singleEnums stringset.Set, mode changeMode) ([]*tricium.Data_Comment, stringset.Set, stringset.Set, map[string]int) {
	var comments []*tricium.Data_Comment
	// Struct that holds line numbers of different tags in histogram
	var metadata *Metadata
	// Buffer that holds current histogram
	var currHistogram []byte
	// Start line number for current histogram
	var histogramStart int
	// If any line in the histogram showed up as an added or removed line in the diff
	var histogramChanged bool
	changedHistograms := make(stringset.Set)
	changedNamespaces := make(stringset.Set)
	namespaceLineNums := make(map[string]int)
	lineNum := 1
	changedIndex := 0
	for scanner.Scan() {
		if changedIndex < len(linesChanged) && lineNum == linesChanged[changedIndex] {
			histogramChanged = true
			changedIndex++
		}
		line := strings.TrimSpace(scanner.Text())
		if currHistogram != nil {
			// Add line to currHistogram if currently between some histogram tags
			currHistogram = append(currHistogram, scanner.Bytes()...)
		}
		if histogramStartPattern.MatchString(line) {
			// Initialize currHistogram and metadata when a new histogram is encountered
			histogramStart = lineNum
			metadata = newMetadata(histogramStart)
			currHistogram = scanner.Bytes()
		} else if strings.HasPrefix(line, histogramEndTag) {
			// Analyze entire histogram after histogram end tag is encountered
			if histogramChanged {
				histogram := bytesToHistogram(currHistogram, metadata)
				changedHistograms.Add(histogram.Name)
				namespace := strings.Split(histogram.Name, ".")[0]
				changedNamespaces.Add(namespace)
				namespaceLineNums[namespace] = metadata.HistogramLineNum
				// Only check new (added) histograms are correct
				if mode == ADDED {
					if comment := checkHistogram(path, currHistogram, metadata, singleEnums); comment != nil {
						comments = append(comments, comment...)
					}
				}
			}
			currHistogram = nil
			histogramChanged = false
		} else if strings.HasPrefix(line, ownerStartTag) {
			if metadata.OwnerLineNum == histogramStart {
				metadata.OwnerLineNum = lineNum
			}
		} else if strings.HasPrefix(line, obsoleteStartTag) {
			metadata.ObsoleteLineNum = lineNum
		} else if neverExpiryCommentPattern.MatchString(line) {
			metadata.HasNeverExpiryComment = true
		}
		lineNum++
	}
	return comments, changedHistograms, changedNamespaces, namespaceLineNums
}

func checkHistogram(path string, histBytes []byte, metadata *Metadata, singleEnums stringset.Set) []*tricium.Data_Comment {
	var comments []*tricium.Data_Comment
	histogram := bytesToHistogram(histBytes, metadata)
	if comment := checkNumOwners(path, histogram, metadata); comment != nil {
		comments = append(comments, comment)
	}
	if comment := checkNonTeamOwner(path, histogram, metadata); comment != nil {
		comments = append(comments, comment)
	}
	if comment := checkUnits(path, histogram, metadata); comment != nil {
		comments = append(comments, comment)
	}
	if comment := checkObsolete(path, histogram, metadata); comment != nil {
		comments = append(comments, comment)
	}
	if expiryComments := checkExpiry(path, histogram, metadata); expiryComments != nil {
		comments = append(comments, expiryComments...)
	}
	if comment := checkEnums(path, histogram, metadata, singleEnums); comment != nil {
		comments = append(comments, comment)
	}
	return comments
}

func bytesToHistogram(histBytes []byte, metadata *Metadata) Histogram {
	var histogram Histogram
	if err := xml.Unmarshal(histBytes, &histogram); err != nil {
		log.Fatalf("WARNING: Failed to unmarshal histogram at line %d", metadata.HistogramLineNum)
	}
	return histogram
}

func checkNumOwners(path string, histogram Histogram, metadata *Metadata) *tricium.Data_Comment {
	if len(histogram.Owners) <= 1 {
		comment := createOwnerComment(oneOwnerError, path, metadata)
		log.Printf("ADDING Comment for %s at line %d: %s", histogram.Name, comment.StartLine, "[ERROR]: One Owner")
		return comment
	}
	return nil
}

func checkNonTeamOwner(path string, histogram Histogram, metadata *Metadata) *tricium.Data_Comment {
	if len(histogram.Owners) > 0 && strings.Contains(histogram.Owners[0], "-") {
		comment := createOwnerComment(firstOwnerTeamError, path, metadata)
		log.Printf("ADDING Comment for %s at line %d: %s", histogram.Name, comment.StartLine, "[ERROR]: First Owner Team")
		return comment
	}
	return nil
}

func createOwnerComment(message string, path string, metadata *Metadata) *tricium.Data_Comment {
	return &tricium.Data_Comment{
		Category:  fmt.Sprintf("%s/%s", category, "Owners"),
		Message:   message,
		Path:      path,
		StartLine: int32(metadata.OwnerLineNum),
	}
}

func checkUnits(path string, histogram Histogram, metadata *Metadata) *tricium.Data_Comment {
	if strings.Contains(histogram.Units, "microseconds") && !microsecondsSummary.MatchString(histogram.Summary) {
		comment := &tricium.Data_Comment{
			Category:  fmt.Sprintf("%s/%s", category, "Units"),
			Message:   unitsMicrosecondsWarning,
			Path:      path,
			StartLine: int32(metadata.HistogramLineNum),
		}
		log.Printf("ADDING Comment for %s at line %d: %s", histogram.Name, comment.StartLine, "[ERROR]: Units Microseconds Bad Summary")
		return comment
	}
	return nil
}

func checkObsolete(path string, histogram Histogram, metadata *Metadata) *tricium.Data_Comment {
	if histogram.Obsolete != "" &&
		!obsoleteMilestonePattern.MatchString(histogram.Obsolete) &&
		!(obsoleteYearPattern.MatchString(histogram.Obsolete) &&
			obsoleteMonthPattern.MatchString(histogram.Obsolete)) {
		comment := &tricium.Data_Comment{
			Category:  fmt.Sprintf("%s/%s", category, "Obsolete"),
			Message:   obsoleteDateError,
			Path:      path,
			StartLine: int32(metadata.ObsoleteLineNum),
		}
		log.Printf("ADDING Comment for %s at line %d: %s", histogram.Name, comment.StartLine, "[ERROR]: Obsolete no date")
		return comment
	}
	return nil
}

func checkExpiry(path string, histogram Histogram, metadata *Metadata) []*tricium.Data_Comment {
	var commentMessage string
	var logMessage string
	var extraComment *tricium.Data_Comment
	if expiry := histogram.Expiry; expiry == "" {
		commentMessage = noExpiryError
		logMessage = "[ERROR]: No Expiry"
	} else if expiry == "never" {
		commentMessage = neverExpiryInfo
		logMessage = "[INFO]: Never Expiry"
		// Add second Tricium comment if an expiry of never has no comment
		if !metadata.HasNeverExpiryComment {
			extraComment = createExpiryComment(neverExpiryError, path, metadata)
			logMessage += " & [ERROR]: No Comment"
		}
	} else {
		dateMatch := expiryDatePattern.MatchString(expiry)
		milestoneMatch := expiryMilestonePattern.MatchString(expiry)
		if dateMatch {
			inputDate, err := time.Parse(dateFormat, expiry)
			if err != nil {
				log.Fatalf("Failed to parse expiry date: %v", err)
			}
			processExpiryDateDiff(inputDate, REGULAR, &commentMessage, &logMessage)
		} else if milestoneMatch {
			milestone, err := strconv.Atoi(expiry[1:])
			if err != nil {
				log.Fatalf("Failed to convert input milestone to integer: %v", err)
			}
			milestoneDate, err := getMilestoneDate(milestone)
			if err != nil {
				commentMessage = milestoneFailure
				logMessage = fmt.Sprintf("[WARNING] Milestone Fetch Failure: %v", err)
			} else {
				processExpiryDateDiff(milestoneDate, MILESTONE, &commentMessage, &logMessage)
			}
		} else {
			commentMessage = badExpiryError
			logMessage = "[ERROR]: Expiry condition badly formatted"
		}
	}
	if commentMessage == "" {
		log.Fatalf("Primary expiry comment should not be empty")
	}
	expiryComments := []*tricium.Data_Comment{createExpiryComment(commentMessage, path, metadata)}
	if extraComment != nil {
		expiryComments = append(expiryComments, extraComment)
	}
	log.Printf("ADDING Comment for %s at line %d: %s", histogram.Name, metadata.HistogramLineNum, logMessage)
	return expiryComments
}

func processExpiryDateDiff(inputDate time.Time, dateType expiryDateType, commentMessage *string, logMessage *string) {
	dateDiff := int(inputDate.Sub(now()).Hours()/24) + 1
	if dateDiff <= 0 {
		*commentMessage = pastExpiryWarning
		*logMessage = "[WARNING]: Expiry in past"
	} else if dateDiff >= 365 {
		*commentMessage = farExpiryWarning
		*logMessage = "[WARNING]: Expiry past one year"
	} else {
		*commentMessage = fmt.Sprintf("[INFO]: Expiry date is in %d days.", dateDiff)
		*logMessage = *commentMessage
	}
	if dateDiff > 180 && dateType == MILESTONE {
		*commentMessage += changeMilestoneExpiry
	}
}

func getMilestoneDateImpl(milestone int) (time.Time, error) {
	var milestoneDate time.Time
	url := fmt.Sprintf("https://chromiumdash.appspot.com/fetch_milestone_schedule?mstone=%d", milestone)
	milestoneClient := http.Client{
		Timeout: time.Second * 2,
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return milestoneDate, err
	}
	res, err := milestoneClient.Do(req)
	if err != nil {
		return milestoneDate, err
	}
	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return milestoneDate, err
	}
	newMilestones := Milestones{}
	err = json.Unmarshal(body, &newMilestones)
	if err != nil {
		return milestoneDate, err
	}
	dateString := newMilestones.Milestones[0].Date
	log.Printf("Fetched branch date %s for milestone %d", dateString, milestone)
	milestoneDate, err = time.Parse(dateMilestoneFormat, dateString)
	if err != nil {
		log.Fatalf("Failed to parse milestone date: %v", err)
	}
	return milestoneDate, nil
}

func createExpiryComment(message string, path string, metadata *Metadata) *tricium.Data_Comment {
	return &tricium.Data_Comment{
		Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
		Message:   message,
		Path:      path,
		StartLine: int32(metadata.HistogramLineNum),
	}
}

func checkEnums(path string, histogram Histogram, metadata *Metadata, singleEnums stringset.Set) *tricium.Data_Comment {
	if singleEnums.Has(histogram.Enum) && !strings.Contains(histogram.Summary, "baseline") {
		log.Printf("ADDING Comment for %s at line %d: %s", histogram.Name, metadata.HistogramLineNum, "Single Element Enum No Baselin")
		return &tricium.Data_Comment{
			Category:  fmt.Sprintf("%s/%s", category, "Enums"),
			Message:   singleElementEnumWarning,
			Path:      path,
			StartLine: int32(metadata.HistogramLineNum),
		}
	}
	return nil
}

func findRemovedHistograms(path string, addedHistograms stringset.Set, removedHistograms stringset.Set) []*tricium.Data_Comment {
	var comments []*tricium.Data_Comment
	for _, histogram := range removedHistograms.Difference(addedHistograms).ToSlice() {
		comment := &tricium.Data_Comment{
			Category: fmt.Sprintf("%s/%s", category, "Removed"),
			Message:  fmt.Sprintf(removedHistogramError, histogram),
			Path:     path,
		}
		log.Printf("ADDING Comment for %s: %s", histogram, "[ERROR]: Removed Histogram")
		comments = append(comments, comment)
	}
	return comments
}

func findAddedNamespaces(path string, addedNamespaces stringset.Set, removedNamespaces stringset.Set, namespaceLineNums map[string]int) []*tricium.Data_Comment {
	var comments []*tricium.Data_Comment
	for _, namespace := range addedNamespaces.Difference(removedNamespaces).ToSlice() {
		comment := &tricium.Data_Comment{
			Category:  fmt.Sprintf("%s/%s", category, "Namespace"),
			Message:   fmt.Sprintf(addedNamespaceWarning, namespace),
			Path:      path,
			StartLine: int32(namespaceLineNums[namespace]),
		}
		log.Printf("ADDING Comment for %s at line %d: %s", namespace, comment.StartLine, "[WARNING]: Added Namespace")
		comments = append(comments, comment)
	}
	return comments
}

// Constructor for creating a Metadata struct with defaultLineNum
func newMetadata(defaultLineNum int) *Metadata {
	return &Metadata{
		HistogramLineNum: defaultLineNum,
		OwnerLineNum:     defaultLineNum,
	}
}
