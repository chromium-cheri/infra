// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"context"
	"flag"
	"hash/fnv"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/common/errors"

	"google.golang.org/api/iterator"

	"infra/experimental/loganalysis/collection/gcs"
)

const predPowerThreshold = 0.98

// LogsInfo summarises all necessary information of a test result's logs.
type LogsInfo struct {
	// LogsURL is the path to the test's logs in the Google Cloud Storage test logs bucket.
	LogsURL string
	// Board is the board name of the test results that was downloaded.
	Board string
	// Status is the status of test for the downloaded logs (usually FAIL/GOOD).
	Status string
}

// LogLine records all necessary information of a log line in the target test result for analysis and comparisons.
type LogLine struct {
	// Original is the original record of a log line.
	Original string
	// Hash is the hash code of the cleaned log line.
	Hash uint32
	// FailNum is the count that the log line matches a failing log among all reference failed test results.
	FailNum int
	// PassNum is the count that the log line matches a passing log among all reference good test results.
	PassNum int
}

var (
	dateFlag    = flag.String("date", "", "test taken date (in the 'yyyymmdd' format)")
	test        = flag.String("test", "", "name of the test that was run")
	taskId      = flag.String("id", "", "task id of the test that was run")
	requiredNum = flag.Int("number", 20, "total required number of reference test results in each test status (FAIL/GOOD)")

	testRE   = regexp.MustCompile(`tast.(\w+).(\w+)(.(\w+))?$`)
	taskIdRE = regexp.MustCompile(`[a-z0-9]+`)

	removalHex = regexp.MustCompile("( )?[+]?0[xX]([0-9a-fA-F]+)(,)?")
	removal    = regexp.MustCompile("[0-9\t]")

	statuses = []string{"FAIL", "GOOD"}
)

func main() {
	flag.Parse()
	if *dateFlag == "" {
		*dateFlag = time.Now().Format("20060102")
	}
	if *test == "" {
		log.Fatalf("Cannot parse --test: please insert the target test name, got: %v", *test)
	}
	if *taskId == "" {
		log.Fatalf("Cannot parse --taskId: please insert the target task id, got: %v", *taskId)
	}
	date, err := time.Parse("20060102", *dateFlag)
	if err != nil {
		log.Fatalf("Cannot parse --date: expected yyyymmdd format, got: %v", err)
	}
	if !testRE.MatchString(*test) {
		log.Fatalf("Cannot parse --test: expected tast.suite.TestCase format, got: %v", *test)
	}
	if !taskIdRE.MatchString(*taskId) {
		log.Fatalf("Cannot parse --taskId: expected a string combined with lower-case characters and numbers, got: %v", *taskId)
	}
	if *requiredNum <= 0 {
		log.Fatalf("Cannot parse --number: expected a positive integer, got: %v", *requiredNum)
	}

	ctx := context.Background()
	logs, err := DownloadTargetLogs(ctx, gcs.ProjectID, date, *test, *taskId)
	if err != nil {
		log.Fatalf("Error finding target logs to download: %v", err)
	}
	if len(logs) != 1 {
		log.Fatalf("Error number of target logs to download: expected a single test result given the input, got: %v", len(logs))
	}
	if logs[0].Status != "FAIL" {
		log.Fatalf("Error test status: expected a FAIL test, got: %v", logs[0].Status)
	}
	contents, err := gcs.ReadFileContents(ctx, gcs.BucketID, gcs.CreateObjectID(logs[0].LogsURL, *test, gcs.BucketID, gcs.LogsName))
	if err != nil {
		log.Fatalf("Error downloading log contents: %v", err)
	}

	logLines := TransformLogLines(strings.Split(string(contents), "\n"))
	var totalFailNum int
	var totalPassNum int
	for _, status := range statuses {
		path := filepath.Join(gcs.StoragePathPrefix, *test, logs[0].Board, status)
		filesInfo, err := ioutil.ReadDir(path + "/")
		if err != nil {
			log.Fatalf("Error in reading reference test logs' directory: %v", err)
		}
		totalNum := len(filesInfo)
		if totalNum >= *requiredNum {
			// TODO(sykq): only go through the latest files rather than all
			for _, fileInfo := range filesInfo {
				hashes, err := TransformFile(filepath.Join(path, fileInfo.Name()))
				if err != nil {
					log.Fatalf("Error in transforming the file: %v", err)
				}
				logLines = CompareLogLines(logLines, status == "FAIL", hashes)
			}
		} else {
			// TODO(sykq): check sub-directories for different boards from the target test board
		}
		if status == "FAIL" {
			totalFailNum = totalNum
		} else {
			totalPassNum = totalNum
		}
	}
	if totalFailNum == 0 {
		log.Fatalf("Error number of failed reference tests: expected a positive integer, got: %v", totalFailNum)
	}
	if totalPassNum == 0 {
		log.Fatalf("Error number of passing reference tests: expected a positive integer, got: %v", totalPassNum)
	}
	for _, line := range logLines {
		if (float32(line.FailNum)/float32(totalFailNum))*(1-(float32(line.PassNum)/float32(totalPassNum))) > predPowerThreshold {
			// TODO(sykq): do more complex visualization rather than printing the line out (we may then need to get the index of line in the log file of the target test rather than its original content)
			log.Println(line.Original)
		}
	}
}

// CompareLogLines updates the matching numbers for log lines of the target test compared to log lines of a specific reference test.
func CompareLogLines(logLines []LogLine, failTestFile bool, hashes []uint32) []LogLine {
	var res []LogLine
	for _, line := range logLines {
		if ContainElement(line.Hash, hashes) {
			if failTestFile {
				line.FailNum += 1
			} else {
				line.PassNum += 1
			}
		}
		res = append(res, line)
	}
	return res
}

// ContainElement judges whether the hash array contains the specific hash.
func ContainElement(hash uint32, hashes []uint32) bool {
	for _, h := range hashes {
		if h == hash {
			return true
		}
	}
	return false
}

// TransformFile transforms a test log file given the reference file path to prepare for further comparisons.
func TransformFile(filePath string) ([]uint32, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, errors.Annotate(err, "open file").Err()
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	var hashes []uint32
	for scanner.Scan() {
		hashes = append(hashes, HashTransfer(CleanLogLine(scanner.Text())))
	}
	return hashes, nil
}

// TransformLogLines transforms log lines of the target test to prepare for further comparisons.
func TransformLogLines(lines []string) []LogLine {
	var res []LogLine
	for _, lo := range lines {
		l := CleanLogLine(lo)
		if l != "" {
			res = append(res, LogLine{lo, HashTransfer(l), 0, 0})
		}
	}
	return res
}

// CleanLogLine cleans each log line by removing hexadecimals, numbers, tabs and test time prefixes.
func CleanLogLine(line string) string {
	l := removalHex.ReplaceAllString(line, "")
	l = removal.ReplaceAllString(l, "")
	l = strings.TrimPrefix(l, "--T::.Z [::.] ")
	l = strings.TrimPrefix(l, "--T::.Z ")
	return l
}

// HashTransfer transfers a string to a hash code.
func HashTransfer(line string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(line))
	return h.Sum32()
}

// DownloadTargetLogs downloads the target logs for analysis satisfying specific requirements in the specified project.
func DownloadTargetLogs(ctx context.Context, projectID string, date time.Time, test string, taskId string) ([]LogsInfo, error) {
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
				_TABLE_SUFFIX = @date
				AND test = @test
				AND task_id = @taskId
	`)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "date", Value: date.Format("20060102")},
		{Name: "test", Value: test},
		{Name: "taskId", Value: taskId},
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
