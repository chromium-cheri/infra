// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package parse parses the output of run_suite, to determine test results.
package parse

import (
	"bufio"
	"encoding/json"
	"strings"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"go.chromium.org/luci/common/errors"
)

const (
	startTag = "#JSON_START#"
	endTag   = "#JSON_END#"
)

// run_suite.py return code meanings, per run_suite_common.py
const (
	codeOK = iota
	codeError
	codeWarning
	codeInfraFailure
	codeSuiteTimout
	codeBoardNotAvailable
	codeInvalidOptions
)

// Possible test statuses, per the tko.tko_status table.
//
// TODO(akeshet): Map these strings to execution report statuses.
var testStatuses = map[string]interface{}{
	"NOSTATUS": nil,
	"ERROR":    nil,
	"ABORT":    nil,
	"FAIL":     nil,
	"WARN":     nil,
	"GOOD":     nil,
	"ALERT":    nil,
	"TEST_NA":  nil,
	"RUNNING":  nil,
}

type report struct {
	AutotestInstance string `json:"autotest_instance"`
	ReturnCode       int    `json:"return_code"`
	ReturnMessage    string `json:"return_message"`
	SuiteJobID       int    `json:"suite_job_id"`
	Tests            map[string]struct {
		Status     string `json:"status"`
		Reason     string `json"reason"`
		LinkToLogs string `json"link_to_logs"`
	} `json:"tests"`
}

// RunSuite parses the output of run_suite.py.
func RunSuite(output string) (*steps.ExecuteResponse, error) {
	json, err := findJSON(output)
	if err != nil {
		return nil, err
	}

	rep, err := parseJSON(json)
	if err != nil {
		return nil, err
	}

	return parseReport(rep)
}

func findJSON(output string) (string, error) {
	scanner := bufio.NewScanner(strings.NewReader(output))

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, startTag) && strings.HasSuffix(line, endTag) {
			line = strings.TrimPrefix(line, startTag)
			line = strings.TrimSuffix(line, endTag)
			return line, nil
		}
	}

	if err := scanner.Err(); err != nil {
		return "", errors.Annotate(scanner.Err(), "find json line").Err()
	}

	return "", errors.Reason("no json output line").Err()
}

func parseJSON(line string) (*report, error) {
	bytes := []byte(line)
	if !json.Valid(bytes) {
		return nil, errors.Reason("invalid json").Err()
	}
	resp := &report{}
	err := json.Unmarshal(bytes, resp)
	if err != nil {
		return nil, errors.Annotate(err, "parse json").Err()
	}
	return resp, nil
}

func parseReport(rep *report) (*steps.ExecuteResponse, error) {
	resp := &steps.ExecuteResponse{}
	for testName, result := range rep.Tests {
		taskResult := &steps.ExecuteResponse_TaskResult{
			Name:    testName,
			TaskUrl: result.LinkToLogs,
		}
		resp.TaskResults = append(resp.TaskResults, taskResult)
	}
	return resp, nil
}
