// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package frontend

import (
	"database/sql"
	"fmt"
	tko_service "infra/appengine/cros-tko/api/tko/v1"
	"time"

	"github.com/golang/protobuf/ptypes"
	"google.golang.org/appengine"

	// import golang sql driver
	_ "github.com/go-sql-driver/mysql"
)

var connectionName = "google.com:chromeos-lab:us-central1:tko"
var dbUser = "readonly-nopw"
var dbName = "chromeos_autotest_db"

func newDB() (*sql.DB, error) {
	if appengine.IsDevAppServer() {
		// Need to run cloud_sql_proxy in a companion process.
		dsn := fmt.Sprintf("%s@tcp(%s)/%s", dbUser, "127.0.0.1", dbName)
		db, err := sql.Open("mysql", dsn)
		if err != nil {
			return nil, err
		}
		return db, nil
	}
	dsn := fmt.Sprintf("%s@cloudsql(%s)/%s", dbUser, connectionName, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func queryID(db *sql.DB, id string, referenceType string) (*tko_service.QueryByIdResponse, error) {
	rows := db.QueryRow("select test_idx, test_name, status, reason, job_tag, test_started_time, test_finished_time, board, platform, build, suite, hostname from tko_test_view_2 as tv, tko_task_references as tr, tko_status as ts where tr.reference_type=? and tr.task_id=? and tr.tko_job_idx=tv.job_idx and test_name!='SERVER_JOB' and tv.status_idx=ts.status_idx", referenceType, id)
	var (
		testName     string
		status       string
		jobTag       string
		startedTime  string
		finishedTime string
		board        string
		model        string
		build        string
		suite        string
		hostName     string
		testID       string
		reason       string
	)
	if err := rows.Scan(&testID, &testName, &status, &reason, &jobTag, &startedTime, &finishedTime, &board, &model, &build, &suite, &hostName); err != nil {
		return nil, err
	}
	stm, err := time.Parse("2006-01-02 15:04:05", startedTime)
	if err != nil {
		return nil, err
	}
	ftm, err := time.Parse("2006-01-02 15:04:05", finishedTime)
	if err != nil {
		return nil, err
	}
	startedTs, err := ptypes.TimestampProto(stm)
	finishedTs, err := ptypes.TimestampProto(ftm)
	meta := &tko_service.Metadata{
		TestName:     testName,
		Path:         jobTag,
		StartedTime:  startedTs,
		FinishedTime: finishedTs,
	}
	crosInfo := &tko_service.ChromeOSInfo{
		Board:         board,
		Model:         model,
		Build:         build,
		Suite:         suite,
		HostName:      hostName,
		ReferenceType: referenceType,
	}
	resp := &tko_service.TestResultInfo{
		TestId: testID,
		Meta:   meta,
		Cros:   crosInfo,
		Status: parse(status),
		Reason: reason,
	}
	return &tko_service.QueryByIdResponse{
		Results: resp,
	}, nil
}

func parse(status string) tko_service.Status {
	switch status {
	case "GOOD":
		return tko_service.Status_TEST_STATUS_SUCCEEDED
	case "TEST_NA":
		return tko_service.Status_TEST_STATUS_NOT_RUN
	default:
		return tko_service.Status_TEST_STATUS_FAILED
	}
}
