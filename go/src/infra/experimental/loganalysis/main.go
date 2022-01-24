// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"hash/fnv"
	"io/fs"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/common/errors"

	"google.golang.org/api/iterator"

	"infra/experimental/loganalysis/collection/gcs"
)

// All log lines with predictive power higher than the set threshold are highlighted in red.
const predPowerThreshold = 0.95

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
	date, err := time.Parse("20060102", *dateFlag)
	if err != nil {
		log.Fatalf("Cannot parse --date: expected yyyymmdd format, got: %v", err)
	}
	if *test == "" {
		log.Fatalf("Cannot parse --test: please insert the target test name, got: %v", *test)
	}
	if !regexp.MustCompile(gcs.TestFormat).MatchString(*test) {
		log.Fatalf("Cannot parse --test: expected tast.suite.TestCase format, got: %v", *test)
	}
	if *taskId == "" {
		log.Fatalf("Cannot parse --taskId: please insert the target task id, got: %v", *taskId)
	}
	if !taskIdRE.MatchString(*taskId) {
		log.Fatalf("Cannot parse --taskId: expected a string combined with lower-case characters and numbers, got: %v", *taskId)
	}
	if *requiredNum <= 0 {
		log.Fatalf("Cannot parse --number: expected a positive integer, got: %v", *requiredNum)
	}

	ctx := context.Background()
	targetLog, err := DownloadTargetLog(ctx, gcs.ProjectID, date, *test, *taskId)
	if err != nil {
		log.Fatalf("Error finding the target log to download: %v", err)
	}
	contents, err := gcs.ReadFileContents(ctx, gcs.BucketID, gcs.CreateObjectID(targetLog.LogsURL, *test, gcs.BucketID, gcs.LogsName))
	if err != nil {
		log.Fatalf("Error downloading log contents: %v", err)
	}
	var logLines []LogLine
	for _, line := range strings.Split(string(contents), "\n") {
		logLines = append(logLines, LogLine{line, hashLine(cleanLogLine(line)), 0, 0})
	}

	var totalFailNum int
	var totalPassNum int
	for _, status := range statuses {
		path := filepath.Join(gcs.StoragePathPrefix, *test, status)
		var totalNum int
		if _, err := os.Stat(filepath.Join(path, targetLog.Board)); os.IsNotExist(err) {
			log.Println("Warning: 0 reference " + status + " test result from the target board " + targetLog.Board + " for the analysis")
		}
		logLines, totalNum, err = CountMatchingNumbers(filepath.Join(path, targetLog.Board), status, logLines)
		if err != nil {
			log.Fatalf("Error in updating log lines to count matching numbers: %v", err)
		}
		if totalNum < *requiredNum {
			log.Println("Warning: not enough number of reference " + status + " test results within the same board, expected:" + strconv.Itoa(*requiredNum) + ", got:" + strconv.Itoa(totalNum))
			boardsDir, err := ioutil.ReadDir(path + "/")
			if err != nil {
				log.Fatalf("Error in reading directory with the specified test name: %v", err)
			}
			boardNames := GetOtherBoardNames(boardsDir, targetLog.Board)
			var num int
			for _, boardName := range boardNames {
				logLines, num, err = CountMatchingNumbers(filepath.Join(path, boardName), status, logLines)
				log.Println("Warning: get " + strconv.Itoa(num) + " reference " + status + " test results from board " + boardName)
				totalNum += num
			}
		}
		if totalNum < *requiredNum {
			log.Println("Warning: not enough number of reference " + status + " test results overall, expected:" + strconv.Itoa(*requiredNum) + ", got:" + strconv.Itoa(totalNum))
		}
		if status == "FAIL" {
			totalFailNum = totalNum
		} else {
			totalPassNum = totalNum
		}
	}
	if totalFailNum == 0 && totalPassNum == 0 {
		log.Fatalf("Error number of reference tests: %v number of FAIL tests and %v number of GOOD tests", totalFailNum, totalPassNum)
	}
	fmt.Println("Please delete the local storage of the downloaded logs in this analysis for result accuracy in the future!")
	fmt.Println("Highlighted Results:")
	for _, line := range logLines {
		if calculatePredictivePower(line.FailNum, line.PassNum, totalFailNum, totalPassNum) > predPowerThreshold {
			fmt.Println(string("\033[31m"), line.Original)
		} else {
			fmt.Println(line.Original)
		}
	}
}

// calculatePredictivePower calculates the predictive power of a log line in the targe test.
func calculatePredictivePower(failNum int, passNum int, totalFailNum int, totalPassNum int) float32 {
	if totalFailNum != 0 && totalPassNum != 0 {
		return (float32(failNum) / float32(totalFailNum)) * (1 - (float32(passNum) / float32(totalPassNum)))
	} else if totalFailNum == 0 {
		log.Println("Warning: " + strconv.Itoa(totalFailNum) + " failed reference tests for the analysis in total, got " + strconv.Itoa(totalPassNum) + " passing reference tests")
		return 1 - (float32(passNum) / float32(totalPassNum))
	} else {
		log.Println("Warning: " + strconv.Itoa(totalPassNum) + " passing reference tests for the analysis in total, got " + strconv.Itoa(totalFailNum) + " failed reference tests")
		return float32(failNum) / float32(totalFailNum)
	}
}

// CountMatchingNumbers counts the matching numbers for each line in the target test result when comparing to reference files in the given path.
func CountMatchingNumbers(path string, status string, logLines []LogLine) ([]LogLine, int, error) {
	filesInfo, err := ioutil.ReadDir(path + "/")
	if err != nil {
		return nil, 0, errors.Annotate(err, "reading reference test results' directory").Err()
	}
	hashesMap, err := transformFilesToHashes(path, filesInfo)
	if err != nil {
		return nil, 0, errors.Annotate(err, "transforming reference files to a map of hashes").Err()
	}
	logLines = compareLogLines(logLines, status == "FAIL", hashesMap)
	return logLines, len(filesInfo), nil
}

// compareLogLines compares log hashes of the target test with the map recorded hashes information of reference tests under a specified test status (FAIL/GOOD).
func compareLogLines(logLines []LogLine, failTest bool, hashesMap map[uint32][]int) []LogLine {
	var res []LogLine
	for _, line := range logLines {
		if lst, exist := hashesMap[line.Hash]; exist {
			if failTest {
				line.FailNum += len(lst)
			} else {
				line.PassNum += len(lst)
			}
		}
		res = append(res, line)
	}
	return res
}

// transformFilesToHashes transforms all reference test logs to a map with the log line hash as key and the corresponding document indexes list as value.
func transformFilesToHashes(path string, filesInfo []fs.FileInfo) (map[uint32][]int, error) {
	res := make(map[uint32][]int)
	for i, fileInfo := range filesInfo {
		hashesRecord := make(map[uint32]bool)
		file, err := os.Open(filepath.Join(path, fileInfo.Name()))
		if err != nil {
			return nil, errors.Annotate(err, "open file").Err()
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			l := cleanLogLine(scanner.Text())
			if l == "" {
				continue
			}
			hash := hashLine(l)
			if _, exist := hashesRecord[hash]; !exist {
				hashesRecord[hash] = true
				if _, exist := res[hash]; exist {
					res[hash] = append(res[hash], i)
				} else {
					res[hash] = []int{i}
				}
			}
		}
		if err := scanner.Err(); err != nil {
			return nil, errors.Annotate(err, "scan file").Err()
		}
	}
	return res, nil
}

// cleanLogLine cleans each log line by removing hexadecimals, numbers, tabs and test time prefixes.
func cleanLogLine(line string) string {
	l := removalHex.ReplaceAllString(line, "")
	l = removal.ReplaceAllString(l, "")
	l = strings.TrimPrefix(l, "--T::.Z [::.] ")
	l = strings.TrimPrefix(l, "--T::.Z ")
	return l
}

// hashLine transforms a string to a hash code.
func hashLine(line string) uint32 {
	// TODO(sykq): handle possible hash collision (when the data size is too large and two different lines refer to the same hash code)
	h := fnv.New32a()
	h.Write([]byte(line))
	return h.Sum32()
}

// GetOtherBoardNames gets board names that saved in the test results' storage of the target test name, which are different to the target board.
func GetOtherBoardNames(boards []fs.FileInfo, targetBoardName string) []string {
	var boardNames []string
	for _, b := range boards {
		if b.Name() != targetBoardName {
			boardNames = append(boardNames, b.Name())
		}
	}
	return boardNames
}

// DownloadTargetLog downloads the target log for analysis satisfying specific requirements in the specified project.
func DownloadTargetLog(ctx context.Context, projectID string, date time.Time, test string, taskId string) (LogsInfo, error) {
	nilInfo := LogsInfo{}
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nilInfo, errors.Annotate(err, "create client").Err()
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
