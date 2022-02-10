// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/ioutil"
	"log"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/storage"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/common/errors"

	"google.golang.org/api/iterator"
)

const (
	projectID = "google.com:stainless-prod"
	bucketID  = "chromeos-test-logs"

	// All downloaded logs from history must be within the bound.
	searchDaysBound = 30
)

// LogsInfo summarises all necessary information of a test result's logs.
type LogsInfo struct {
	// LogsURL is the path to the test's logs in the Google Cloud Storage test logs bucket.
	LogsURL string
	// Board is the board name of the test results that was downloaded.
	Board string
	// Status is the status of test for the downloaded logs (usually FAIL/GOOD).
	Status string
	// Reason is the failure reason of a failing test (or null for a passing test).
	Reason string
}

// LogLine records all necessary information of a log line in the target test result for analysis and comparisons.
type LogLine struct {
	// Original is the original record of a log line.
	Original string
	// Hash is the hash code of the cleaned log line.
	Hash uint64
	// FailCount is the count that the log line matches a failing log among all reference failed test results.
	FailCount int
	// PassCount is the count that the log line matches a passing log among all reference good test results.
	PassCount int
}

// ReferenceURLs records all log URLs of reference tests.
type ReferenceURLs struct {
	// FailTarget is for failing logs with the same board as the target test.
	FailTarget []string
	// PassTarget is for passing logs with the same board as the target test.
	PassTarget []string
	// FailOther is for failing logs with different boards from the target test.
	FailOther []string
	// PassOther is for passing logs with different boards from the target test.
	PassOther []string
}

// HighlightedLine is a single line that will be displayed to the user.
type HighlightedLine struct {
	// Content is the original content of a log line.
	Content string
	// Power is the predictive power of a log line.
	Power float64
	// Saturation is calculated by the predictive power to achieve the highlighted colour.
	Saturation int
}

// WebData lists all analysis data that need to be shown in the website for users.
type WebData struct {
	// Warnings are warnings related to smaller number of target reference tests that need to be shown to users.
	Warnings []string
	// HighlightedLines are analysis results of target log lines to print out.
	HighlightedLines []HighlightedLine
}

var (
	dateFlag    = flag.String("date", "", "test taken date (in the 'yyyymmdd' format)")
	test        = flag.String("test", "", "name of the test that was run")
	taskID      = flag.String("id", "", "task id of the test that was run")
	requiredNum = flag.Int("number", 20, "total required number of reference test results in each test status (FAIL/GOOD)")
	port        = flag.String("port", ":3000", "port number of web server (in the ':number' format)")
	logsName    = flag.String("log", "log.txt", "name of the logs file (log.txt/messages in the current version)")

	taskIDRE   = regexp.MustCompile(`[a-z0-9]+`)
	testRE     = regexp.MustCompile(`tast.(\w+).(\w+)(.(\w+))?$`)
	portRE     = regexp.MustCompile(`^:[0-9]+`)
	logsNameRE = regexp.MustCompile(`[a-z]+(.txt)?`)

	removal        = regexp.MustCompile(`[0-9\t\n]`)
	removalHex     = regexp.MustCompile(`( )?[+]?0[xX]([0-9a-fA-F]+)(,)?`)
	removalBracket = regexp.MustCompile(`(\[(.+)\])|(\{(.+)\})|(\((.+)\))|(\<(.+)\>)`)
	shortenSign    = regexp.MustCompile(`[%]+`)

	statuses = []string{"GOOD", "FAIL"}

	tpl *template.Template
)

func main() {
	flag.Parse()
	if *dateFlag == "" {
		*dateFlag = time.Now().Format("20060102")
	}
	date, err := time.Parse("20060102", *dateFlag)
	if err != nil {
		log.Fatalf("Cannot parse --date: expected yyyymmdd format, got: %v", err)
	}
	if *test == "" {
		log.Fatalf("Cannot parse --test: please insert the target test name, got: %v", *test)
	}
	if !testRE.MatchString(*test) {
		log.Fatalf("Cannot parse --test: expected tast.suite.TestCase format, got: %v", *test)
	}
	if *taskID == "" {
		log.Fatalf("Cannot parse --taskID: please insert the target task ID, got: %v", *taskID)
	}
	if !taskIDRE.MatchString(*taskID) {
		log.Fatalf("Cannot parse --taskID: expected a string combined with lower-case characters and numbers, got: %v", *taskID)
	}
	if *requiredNum <= 0 {
		log.Fatalf("Cannot parse --number: expected a positive integer, got: %v", *requiredNum)
	}
	if !portRE.MatchString(*port) {
		log.Fatalf("Cannot parse --port: expected a :number format string, got: %v", *port)
	}
	if !logsNameRE.MatchString(*logsName) {
		log.Fatalf("Cannot parse --logsName: expected a string as the log file's name, got: %v", *logsName)
	}

	ctx := context.Background()
	targetLog, err := loadTargetLog(ctx, date, *test, *taskID)
	if err != nil {
		log.Fatalf("Error finding the target log information to download: %v", err)
	}
	reasonFormat := cleanReasonForFormat(targetLog.Reason)
	logLines, err := saveLineStatistics(ctx, targetLog, *test, *logsName)
	if err != nil {
		log.Fatalf("Error saving log line statistics: %v", err)
	}
	referenceURLs, err := findReferenceLogURLs(ctx, date, *test, targetLog.Board, *taskID, reasonFormat, *requiredNum, searchDaysBound)
	if err != nil {
		log.Fatalf("Error finding log urls of all reference logs: %v", err)
	}
	logLines, totalFails, totalPasses, warnings := analyzeAllLogs(ctx, logLines, referenceURLs, statuses, *test, *logsName, *requiredNum)
	if totalFails == 0 || totalPasses == 0 {
		log.Fatalf("Error due to zero (failing and/or passing) reference tests: got %v failing and %v passing references", totalFails, totalPasses)
	}

	log.Println("Loading the highlighter web...")
	tpl = template.Must(template.ParseFiles("demo.html"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := WebData{
			Warnings:         warnings,
			HighlightedLines: highlightLines(totalFails, totalPasses, logLines),
		}
		log.Println("Refresh the web page")
		err := tpl.Execute(w, data)
		if err != nil {
			log.Println("execute template: ", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
	})
	log.Fatal(http.ListenAndServe(*port, nil))
}

// cleanReasonForFormat gets the failure reason format of the target test by cleaning useless data.
func cleanReasonForFormat(reason string) string {
	reason = removal.ReplaceAllString(reason, "%")
	reason = removalBracket.ReplaceAllString(reason, "%")
	reason = shortenSign.ReplaceAllString(reason, "%")
	return reason
}

// highlightLines highlights log lines with different colours and saturations based on their predictive powers.
func highlightLines(totalFails int, totalPasses int, logLines []LogLine) []HighlightedLine {
	var res []HighlightedLine
	for _, line := range logLines {
		predPower := calculatePredictivePower(line.FailCount, line.PassCount, totalFails, totalPasses)
		// Saturation is calculated to make S in HSL colour change steadily from deep red (power=1.0) to lighter red to grey (power=0.5) to lighter green to deep green (power=0) when the predictive power decreases.
		saturation := int(math.Floor(math.Abs(predPower-0.5) * 200))
		// Predictive power is multiplied by 100 and rounded as an integer to show users.
		res = append(res, HighlightedLine{line.Original, math.Round(predPower * 100), saturation})
	}
	return res
}

// calculatePredictivePower calculates the predictive power of a log line in the target test.
func calculatePredictivePower(failCount, passCount, totalFails, totalPasses int) float64 {
	return (float64(failCount) / float64(totalFails)) * (1 - (float64(passCount) / float64(totalPasses)))
}

// analyzeAllLogs updates saved statistics of target log lines referring to all reference logs.
func analyzeAllLogs(ctx context.Context, logLines []LogLine, urls ReferenceURLs, statuses []string, test, logsName string, requiredNum int) ([]LogLine, int, int, []string) {
	var totalFails int
	var totalPasses int
	var warnings []string
	for _, status := range statuses {
		if status == "FAIL" {
			logLines, totalFails, warnings = analyzeOneStatusLogs(ctx, logLines, warnings, urls.FailTarget, urls.FailOther, status, test, logsName, requiredNum)
		} else {
			logLines, totalPasses, warnings = analyzeOneStatusLogs(ctx, logLines, warnings, urls.PassTarget, urls.PassOther, status, test, logsName, requiredNum)
		}
	}
	if totalFails < requiredNum || totalPasses < requiredNum {
		warnings = append(warnings, "Analysis might be inaccurate, insufficient (passing and/or failing) references overall.")
	}
	return logLines, totalFails, totalPasses, warnings
}

// analyzeOneStatusLogs updates saved statistics of target log lines referring to reference logs from a specific test status.
func analyzeOneStatusLogs(ctx context.Context, logLines []LogLine, warnings, targetURLs, otherURLs []string, status, test, logsName string, requiredNum int) ([]LogLine, int, []string) {
	var count int
	fileCountByHash := make(map[uint64]int)
	fileCountByHash, count = transformLogsToHashes(ctx, targetURLs, test, logsName, count, requiredNum, fileCountByHash)
	if count < requiredNum {
		warnings = append(warnings, "Analysis may be inaccurate, insufficient "+status+" references from the target board (required:"+strconv.Itoa(requiredNum)+", got:"+strconv.Itoa(count)+").")
	}
	fileCountByHash, count = transformLogsToHashes(ctx, otherURLs, test, logsName, count, requiredNum, fileCountByHash)
	logLines = compareLogLines(logLines, status == "FAIL", fileCountByHash)
	return logLines, count, warnings
}

// compareLogLines compares log hashes of the target test with the recorded hashes information of reference tests under a specified test status (FAIL/GOOD).
func compareLogLines(logLines []LogLine, testFailed bool, fileCountByHash map[uint64]int) []LogLine {
	var res []LogLine
	for _, line := range logLines {
		if count, exist := fileCountByHash[line.Hash]; exist {
			if testFailed {
				line.FailCount += count
			} else {
				line.PassCount += count
			}
		}
		res = append(res, line)
	}
	return res
}

// transformLogsToHashes transforms all reference test logs to hashes given a group of log URLs.
func transformLogsToHashes(ctx context.Context, urls []string, test, logsName string, count, requiredNum int, fileCountByHash map[uint64]int) (map[uint64]int, int) {
	for _, url := range urls {
		if count >= requiredNum {
			break
		}
		contents, err := readFileContents(ctx, url, logsName, test)
		if err != nil {
			log.Println("Warning: cannot read contents of a test log with logsURL: " + url)
			continue
		}
		fileCountByHash = addSingleLogToHashes(contents, fileCountByHash)
		count += 1
	}
	return fileCountByHash, count
}

// addSingleLogToHashes adds a reference log content to a map with the log line hash as key and its count in all same-status reference logs as value.
func addSingleLogToHashes(contents []byte, fileCountByHash map[uint64]int) map[uint64]int {
	hashesRecord := make(map[uint64]bool)
	for _, l := range strings.Split(string(contents), "\n") {
		l = cleanLogLine(l)
		if l == "" {
			continue
		}
		hash := hashLine(l)
		if _, exist := hashesRecord[hash]; !exist {
			hashesRecord[hash] = true
			fileCountByHash[hash] += 1
		}
	}
	return fileCountByHash
}

// saveLineStatistics saves log line statistics for all lines of the target log with the original contents and the corresponding hash codes.
func saveLineStatistics(ctx context.Context, info LogsInfo, test, logsName string) ([]LogLine, error) {
	contents, err := readFileContents(ctx, info.LogsURL, logsName, test)
	if err != nil {
		return nil, errors.Annotate(err, "download log contents").Err()
	}
	var logLines []LogLine
	for _, line := range strings.Split(string(contents), "\n") {
		logLines = append(logLines, LogLine{line, hashLine(cleanLogLine(line)), 0, 0})
	}
	return logLines, nil
}

// cleanLogLine cleans each log line by removing hexadecimals, numbers, tabs and test time prefixes.
func cleanLogLine(line string) string {
	line = removalHex.ReplaceAllString(line, "")
	line = removal.ReplaceAllString(line, "")
	line = strings.TrimPrefix(line, "--T::.Z [::.] ")
	line = strings.TrimPrefix(line, "--T::.Z ")
	return line
}

// hashLine transforms a string to a hash code.
func hashLine(line string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(line))
	return h.Sum64()
}

// findReferenceLogURLs finds the log URLs of all reference logs.
func findReferenceLogURLs(ctx context.Context, date time.Time, test, board, targetTaskID, reasonFormat string, requiredNum, searchDaysBound int) (ReferenceURLs, error) {
	var failTargetURLs []string
	var passTargetURLs []string
	var failOtherURLs []string
	var passOtherURLs []string
	remainingFails := requiredNum
	remainingPasses := requiredNum
	currentDate := date
	// Terminates log downloads if the number of files for the specified board reaches expectations or if the test searching date is more than the required bound;
	// otherwise, queries test results with the specific test name from different boards day by day.
	for (remainingFails > 0 || remainingPasses > 0) && currentDate.After(time.Now().AddDate(0, 0, -searchDaysBound)) {
		logs, err := findDailyLogsToDownload(ctx, currentDate, date, test, targetTaskID, reasonFormat, remainingFails > 0, remainingPasses > 0)
		if err != nil {
			return ReferenceURLs{nil, nil, nil, nil}, errors.Annotate(err, "find daily reference logs to download").Err()
		}
		currentDate = currentDate.AddDate(0, 0, -1)
		for _, info := range logs {
			if info.Status != "FAIL" && info.Status != "GOOD" {
				continue
			}
			if info.Board == board {
				if info.Status == "FAIL" {
					failTargetURLs = append(failTargetURLs, info.LogsURL)
					remainingFails -= 1
				} else {
					passTargetURLs = append(passTargetURLs, info.LogsURL)
					remainingPasses -= 1
				}
			} else {
				if info.Status == "FAIL" {
					failOtherURLs = append(failOtherURLs, info.LogsURL)
				} else {
					passOtherURLs = append(passOtherURLs, info.LogsURL)
				}
			}
		}
	}
	return ReferenceURLs{failTargetURLs, passTargetURLs, failOtherURLs, passOtherURLs}, nil
}

// findDailyLogsToDownload finds daily reference logs satisfying specific requirements using BigQuery.
func findDailyLogsToDownload(ctx context.Context, currentDate, targetDate time.Time, test, targetTaskID, reasonFormat string, requireFailTest, requirePassTest bool) ([]LogsInfo, error) {
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nil, errors.Annotate(err, "create client").Err()
	}
	q := client.Query(`
			SELECT
				logs_url AS LogsURL,
				board AS Board,
				status AS Status
			FROM ` + "`google.com:stainless-prod.stainless.tests*`" + `
			WHERE
				_TABLE_SUFFIX = @currentDate
				AND ((@requireFailTest AND status = "FAIL" AND reason LIKE @reasonFormat)
					OR (@requirePassTest AND status = "GOOD"))
				AND logs_url LIKE '/browse/chromeos-test-logs/%'
				AND test = @test
				AND (_TABLE_SUFFIX != @targetDate OR task_id != @targetTaskID)
	`)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "currentDate", Value: currentDate.Format("20060102")},
		{Name: "requireFailTest", Value: requireFailTest},
		{Name: "requirePassTest", Value: requirePassTest},
		{Name: "test", Value: test},
		{Name: "targetDate", Value: targetDate.Format("20060102")},
		{Name: "targetTaskID", Value: targetTaskID},
		{Name: "reasonFormat", Value: reasonFormat},
	}
	logsIterator, err := q.Read(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "read logs information with bigquery").Err()
	}
	var logs []LogsInfo
	for {
		var info LogsInfo
		err := logsIterator.Next(&info)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, errors.Annotate(err, "iterate logs").Err()
		}
		logs = append(logs, info)
	}
	return logs, nil
}

// loadTargetLog loads the target log for analysis.
func loadTargetLog(ctx context.Context, date time.Time, test, taskID string) (LogsInfo, error) {
	nilInfo := LogsInfo{}
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nilInfo, errors.Annotate(err, "create client").Err()
	}
	q := client.Query(`
			SELECT
				logs_url AS LogsURL,
				board AS Board,
				status AS Status,
				reason AS Reason
			FROM ` + "`google.com:stainless-prod.stainless.tests*`" + `
			WHERE
				_TABLE_SUFFIX = @date
				AND test = @test
				AND task_id = @taskID
	`)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "date", Value: date.Format("20060102")},
		{Name: "test", Value: test},
		{Name: "taskID", Value: taskID},
	}
	logsIterator, err := q.Read(ctx)
	if err != nil {
		return nilInfo, errors.Annotate(err, "read logs information with bigquery").Err()
	}
	var logs []LogsInfo
	for {
		var info LogsInfo
		err := logsIterator.Next(&info)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nilInfo, errors.Annotate(err, "iterate logs").Err()
		}
		logs = append(logs, info)
	}
	if len(logs) != 1 {
		return nilInfo, fmt.Errorf("error number of target logs to download: expected a single test result, got: %v", len(logs))
	}
	if logs[0].Status != "FAIL" {
		return nilInfo, fmt.Errorf("error test status: expected a FAIL test, got: %v", logs[0].Status)
	}
	return logs[0], nil
}

// readFileContents reads logs file contents given the basic information of a log.
func readFileContents(ctx context.Context, logsURL, logsName, test string) ([]byte, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "create client").Err()
	}
	r, err := client.Bucket(bucketID).Object(createObjectID(logsURL, test, bucketID, logsName)).NewReader(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "create reader").Err()
	}
	defer r.Close()
	bytes, err := ioutil.ReadAll(r)
	if err != nil {
		return nil, errors.Annotate(err, "read logs file contents").Err()
	}
	return bytes, nil
}

// createObjectID creates object ID for a log given its basic information.
func createObjectID(logsURL, test, bucketID, logsName string) string {
	return strings.TrimPrefix(logsURL, "/browse/"+bucketID+"/") + "/autoserv_test/tast/results/tests/" + test[5:] + "/" + logsName
}
