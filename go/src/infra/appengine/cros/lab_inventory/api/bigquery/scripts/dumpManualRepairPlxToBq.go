// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/csv"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/datastore"
	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/logging"

	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
	ds "infra/libs/cros/lab_inventory/datastore"
	invprotos "infra/libs/cros/lab_inventory/protos"
)

var project string = "cros-lab-inventory"

func main() {
	// Open the file
	csvfile, err := os.Open("plx_manual_repair_20201005113210.csv")
	if err != nil {
		log.Fatalln("Couldn't open the csv file", err)
	}

	// Parse the file
	r := csv.NewReader(csvfile)
	var records []*invprotos.DeviceManualRepairRecord

	// Skip headers
	record, err := r.Read()

	// Iterate through the records
	for {
		// Read each record from csv
		record, err = r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		records = append(records, createRecordFromCsvRow(record))
	}

	// dumpManualRepairPlxToBQ(records)
}

// createRecordFromCsvRow takes a csv row with the listed columns and parses it
// into a DeviceManualRepairRecord. All fields are accounted for unless
// specified otherwise.
//
// Original PLX Table exported CSV
// Column number - Column name
// 0 - date (omitted)
// 1 - hostname
// 2 - repair_type
// 3 - dut_asset_tag (lots of empty records)
// 4 - servo_v3 (omitted)
// 5 - servo_type_a (omitted)
// 6 - servo_type_c (omitted)
// 7 - labstation_type (omitted)
// 8 - model (omitted)
// 9 - phase (omitted)
// 10 - buganizer_bug
// 11 - diagnosis
// 12 - fix_procedure
// 13 - read_log
// 14 - fix_labstation -> Labstation->power-cycle
// 15 - fix_reset_servo -> Servo board->power-cycle
// 16 - fix_yoshi_cable_servo_micro -> Yoshi Cable->Replaced Yoshi Cable
// 17 - visual_inspection (omitted)
// 18 - check_fix_power_for_dut -> Charger->Other
// 19 - troubleshoot_dut -> DUT->Other
// 20 - reimage_reflash_dut -> DUT->Reimage
// 21 - host_location_updated
// 22 - fixed
// 23 - total_repair_time
// 24 - dut_started_repairing (omitted; use timestamp)
// 25 - dut_finished_repairing (omitted; use timestamp)
// 26 - dut_finished_repairing_timestamp
// 27 - dut_started_repairing_timestamp
// 28 - claimed_by
func createRecordFromCsvRow(row []string) *invprotos.DeviceManualRepairRecord {
	var additionalComments string

	hostname := row[1]
	repairTargetType := mapRepairType(row[2])

	var assetTag string
	if len(row[3]) > 0 {
		assetTag = row[3]
	} else {
		assetTag = getCurrentAssetTag(hostname)
	}
	log.Println(assetTag)

	repairState := invprotos.DeviceManualRepairRecord_STATE_COMPLETED
	buganizerBugURL := row[10]
	diagnosis := row[11]
	repairProcedure := row[12]

	labstationRepairActions := getLabstationRepairActions(row)
	servoRepairActions := getServoRepairActions(row)
	yoshiRepairActions := getYoshiRepairActions(row)
	chargerRepairActions, additionalComments := getChargerRepairActions(row, additionalComments)
	dutRepairActions, additionalComments := getDutRepairActions(row, additionalComments)

	// If record fixed field is not boolean, mark as fixed by default.
	issueFixed, err := strconv.ParseBool(row[22])
	if err != nil {
		log.Println("Record has no fixed field; marking as fixed")
		issueFixed = true
	}

	// Include LDAP only when field is not null. Otherwise, blank.
	var userLdap string
	if len(row[28]) > 0 && row[28] != "null" {
		userLdap = row[28] + "@google.com"
	}

	// Set default time taken to 0 if not parseable.
	timeTaken64, err := strconv.ParseInt(row[23], 10, 64)
	if err != nil {
		// log.Println("Record has no total_repair_time")
		timeTaken64 = 0
	}
	timeTaken := int32(timeTaken64)

	createdTimestamp, err := strconv.ParseInt(row[27], 10, 64)
	if err != nil {
		log.Println("Record has no dut_started_repairing_timestamp")
	}
	createdSeconds := createdTimestamp / 1000000

	var completedTimestamp int64
	if len(row[25]) > 0 && row[25] != "null" {
		completedTimestamp, err = strconv.ParseInt(row[26], 10, 64)
	}
	if err != nil {
		log.Println("Record has no dut_finished_repairing_timestamp")
	}
	completedSeconds := completedTimestamp / 1000000

	var updatedSeconds int64
	if completedSeconds != 0 {
		updatedSeconds = completedSeconds
	} else if createdSeconds != 0 {
		updatedSeconds = createdSeconds
	}

	return &invprotos.DeviceManualRepairRecord{
		Hostname:                hostname,
		AssetTag:                assetTag,
		RepairTargetType:        repairTargetType,
		RepairState:             repairState,
		BuganizerBugUrl:         buganizerBugURL,
		Diagnosis:               diagnosis,
		RepairProcedure:         repairProcedure,
		LabstationRepairActions: labstationRepairActions,
		ServoRepairActions:      servoRepairActions,
		YoshiRepairActions:      yoshiRepairActions,
		ChargerRepairActions:    chargerRepairActions,
		DutRepairActions:        dutRepairActions,
		IssueFixed:              issueFixed,
		UserLdap:                userLdap,
		TimeTaken:               timeTaken,
		CreatedTime:             &timestamp.Timestamp{Seconds: createdSeconds, Nanos: 0},
		UpdatedTime:             &timestamp.Timestamp{Seconds: updatedSeconds, Nanos: 0},
		CompletedTime:           &timestamp.Timestamp{Seconds: completedSeconds, Nanos: 0},
		AdditionalComments:      additionalComments,
	}
}

// mapRepairType maps the repair type string from the PLX table to the proto enum.
func mapRepairType(rt string) invprotos.DeviceManualRepairRecord_RepairTargetType {
	lowerRt := strings.ToLower(rt)

	switch lowerRt {
	case "labstation":
		return invprotos.DeviceManualRepairRecord_TYPE_LABSTATION
	case "servo":
		return invprotos.DeviceManualRepairRecord_TYPE_SERVO
	default:
		return invprotos.DeviceManualRepairRecord_TYPE_DUT
	}
}

func getCurrentAssetTag(hostname string) string {
	ctx := context.Background()
	dsClient, err := datastore.NewClient(ctx, project)
	q := datastore.NewQuery(ds.DeviceManualRepairRecordEntityKind).Filter("hostname =", hostname)

	var entities []*ds.DeviceManualRepairRecordEntity
	_, err = dsClient.GetAll(ctx, q, &entities)
	if err != nil {
		log.Println("Failed to query from datastore: %s", err)
		return "null"
	}

	if len(entities) == 0 {
		return "null"
	}

	r := entities[0]
	return r.AssetTag
}

func getLabstationRepairActions(row []string) []invprotos.LabstationRepairAction {
	var labstationRepairActions []invprotos.LabstationRepairAction
	action, err := strconv.ParseBool(row[14])
	if err == nil && action {
		labstationRepairActions = append(labstationRepairActions, invprotos.LabstationRepairAction_LABSTATION_POWER_CYCLE)
	}
	return labstationRepairActions
}

func getServoRepairActions(row []string) []invprotos.ServoRepairAction {
	var servoRepairActions []invprotos.ServoRepairAction
	action, err := strconv.ParseBool(row[15])
	if err == nil && action {
		servoRepairActions = append(servoRepairActions, invprotos.ServoRepairAction_SERVO_POWER_CYCLE)
	}
	return servoRepairActions
}

func getYoshiRepairActions(row []string) []invprotos.YoshiRepairAction {
	var yoshiRepairActions []invprotos.YoshiRepairAction
	action, err := strconv.ParseBool(row[16])
	if err == nil && action {
		yoshiRepairActions = append(yoshiRepairActions, invprotos.YoshiRepairAction_YOSHI_REPLACE)
	}
	return yoshiRepairActions
}

func getChargerRepairActions(row []string, additionalComments string) ([]invprotos.ChargerRepairAction, string) {
	var chargerRepairActions []invprotos.ChargerRepairAction
	action, err := strconv.ParseBool(row[18])
	if err == nil && action {
		chargerRepairActions = append(chargerRepairActions, invprotos.ChargerRepairAction_CHARGER_OTHER)
		additionalComments += "check_fix_power_for_dut\n"
	}
	return chargerRepairActions, additionalComments
}

func getDutRepairActions(row []string, additionalComments string) ([]invprotos.DutRepairAction, string) {
	var dutRepairActions []invprotos.DutRepairAction
	visualInspection, err := strconv.ParseBool(row[17])
	troubleshootDut, err2 := strconv.ParseBool(row[19])
	if (err == nil && visualInspection) || (err2 == nil && troubleshootDut) {
		dutRepairActions = append(dutRepairActions, invprotos.DutRepairAction_DUT_OTHER)
	}

	if err == nil && visualInspection {
		additionalComments += "visual_inspection\n"
	}

	if err2 == nil && troubleshootDut {
		additionalComments += "troubleshoot_dut\n"
	}

	reimageDut, err := strconv.ParseBool(row[20])
	if err == nil && reimageDut {
		dutRepairActions = append(dutRepairActions, invprotos.DutRepairAction_DUT_REIMAGE_PROD)
	}
	return dutRepairActions, additionalComments
}

func dumpManualRepairPlxToBQ(records []*invprotos.DeviceManualRepairRecord) error {
	ctx := context.Background()
	logging.Infof(ctx, "Start to dump manual repair records to bigquery")
	dataset := "inventory"
	table := "manual_repair_records"

	client, err := bigquery.NewClient(ctx, project)
	if err != nil {
		return err
	}
	up := bq.NewUploader(ctx, client, dataset, table)
	up.SkipInvalidRows = true
	up.IgnoreUnknownValues = true

	logging.Debugf(ctx, "Preparing manual repair records for BigQuery")
	msgs := make([]proto.Message, len(records))
	for i, r := range records {
		id, err := ds.GenerateRepairRecordID(r.Hostname, r.AssetTag, r.CreatedTime.String())
		if err != nil {
			panic(err)
		}

		msgs[i] = &apibq.DeviceManualRepairRecordRow{
			RepairRecordId: id,
			RepairRecord:   r,
		}
	}

	logging.Debugf(ctx, "Uploading %d PLX records of manual repair records", len(msgs))
	if err := up.Put(ctx, msgs...); err != nil {
		return err
	}

	return nil
}
