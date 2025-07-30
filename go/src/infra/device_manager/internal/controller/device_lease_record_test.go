// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestCheckLeaseIdempotency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ftt.Run("CheckLeaseIdempotency", t, func(t *ftt.Test) {
		t.Run("CheckLeaseIdempotency: valid request", func(t *ftt.Test) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()

			timeNow := time.Now()
			rows := sqlmock.NewRows([]string{
				"id",
				"idempotency_key",
				"dut_id",
				"device_id",
				"device_address",
				"device_type",
				"owner_id",
				"leased_time",
				"released_time",
				"expiration_time",
				"last_updated_time"}).
				AddRow(
					"test-lease-record-1",
					"fe20140c-b1aa-4953-90fc-d15677df0c6a",
					"test-dut-id",
					"test-device-1",
					"1.1.1.1:1",
					"DEVICE_TYPE_PHYSICAL",
					"test-owner-id-1",
					timeNow,
					timeNow,
					timeNow.Add(time.Hour*1),
					timeNow,
				)

			mock.ExpectQuery(regexp.QuoteMeta(`
				SELECT
					id,
					idempotency_key,
					dut_id,
					device_id,
					device_address,
					device_type,
					owner_id,
					leased_time,
					released_time,
					expiration_time,
					last_updated_time
				FROM "DeviceLeaseRecords"
				WHERE idempotency_key=$1;`)).
				WithArgs("fe20140c-b1aa-4953-90fc-d15677df0c6a").
				WillReturnRows(rows)

			rsp, err := CheckLeaseIdempotency(ctx, db, "fe20140c-b1aa-4953-90fc-d15677df0c6a")
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, rsp, should.Match(&api.LeaseDeviceResponse{
				DeviceLease: &api.DeviceLeaseRecord{
					Id:             "test-lease-record-1",
					IdempotencyKey: "fe20140c-b1aa-4953-90fc-d15677df0c6a",
					DutId:          "test-dut-id",
					DeviceId:       "test-device-1",
					DeviceAddress: &api.DeviceAddress{
						Host: "1.1.1.1",
						Port: 1,
					},
					DeviceType:      api.DeviceType_DEVICE_TYPE_PHYSICAL,
					LeasedTime:      timestamppb.New(timeNow),
					ReleasedTime:    timestamppb.New(timeNow),
					ExpirationTime:  timestamppb.New(timeNow.Add(time.Hour * 1)),
					LastUpdatedTime: timestamppb.New(timeNow),
				},
			}))
		})
		t.Run("CheckLeaseIdempotency: invalid request; expired record", func(t *ftt.Test) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()

			timeNow := time.Now()
			rows := sqlmock.NewRows([]string{
				"id",
				"idempotency_key",
				"dut_id",
				"device_id",
				"device_address",
				"device_type",
				"owner_id",
				"leased_time",
				"released_time",
				"expiration_time",
				"last_updated_time"}).
				AddRow(
					"test-lease-record-1",
					"fe20140c-b1aa-4953-90fc-d15677df0c6a",
					"test-dut-id",
					"test-device-1",
					"1.1.1.1:1",
					"DEVICE_TYPE_PHYSICAL",
					"test-owner-id-1",
					timeNow,
					timeNow,
					timeNow,
					timeNow,
				)

			mock.ExpectQuery(regexp.QuoteMeta(`
				SELECT
					id,
					idempotency_key,
					dut_id,
					device_id,
					device_address,
					device_type,
					owner_id,
					leased_time,
					released_time,
					expiration_time,
					last_updated_time
				FROM "DeviceLeaseRecords"
				WHERE idempotency_key=$1;`)).
				WithArgs("fe20140c-b1aa-4953-90fc-d15677df0c6a").
				WillReturnRows(rows)

			rsp, err := CheckLeaseIdempotency(ctx, db, "fe20140c-b1aa-4953-90fc-d15677df0c6a")
			assert.Loosely(t, err, should.ErrLike("DeviceLeaseRecord found with same idempotency key but is already expired"))
			assert.Loosely(t, rsp, should.Match(&api.LeaseDeviceResponse{}))
		})
	})
}

func TestCheckExtensionIdempotency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ftt.Run("CheckExtensionIdempotency", t, func(t *ftt.Test) {
		t.Run("CheckExtensionIdempotency: valid request", func(t *ftt.Test) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()

			timeNow := time.Now()
			rows := sqlmock.NewRows([]string{
				"id",
				"lease_id",
				"idempotency_key",
				"extend_duration",
				"request_time",
				"expiration_time"}).
				AddRow(
					"test-extend-record-1",
					"test-lease-record-1",
					"fe20140c-b1aa-4953-90fc-d15677df0c6a",
					600,
					timeNow,
					timeNow.Add(time.Minute*10),
				)

			mock.ExpectQuery(regexp.QuoteMeta(`
				SELECT
					id,
					lease_id,
					idempotency_key,
					extend_duration,
					request_time,
					expiration_time
				FROM "ExtendLeaseRequests"
				WHERE idempotency_key=$1;`)).
				WithArgs("fe20140c-b1aa-4953-90fc-d15677df0c6a").
				WillReturnRows(rows)

			rsp, err := CheckExtensionIdempotency(ctx, db, "fe20140c-b1aa-4953-90fc-d15677df0c6a")
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, rsp, should.Match(&api.ExtendLeaseResponse{
				LeaseId:        "test-lease-record-1",
				ExpirationTime: timestamppb.New(timeNow.Add(time.Minute * 10)),
			}))
		})
	})
}

func TestListDeviceLeases(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ftt.Run("ListDeviceLeases", t, func(t *ftt.Test) {
		t.Run("ListDeviceLeases: valid request", func(t *ftt.Test) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()

			timeNow := time.Now()
			rows := sqlmock.NewRows([]string{
				"id",
				"dut_id",
				"device_id",
				"device_address",
				"device_type",
				"owner_id",
				"leased_time",
				"released_time",
				"expiration_time",
				"last_updated_time",
				"user_payload"}).
				AddRow(
					"test-lease-record-1",
					"test-dut-id",
					"test-device-1",
					"1.1.1.1:1",
					"DEVICE_TYPE_PHYSICAL",
					"test-owner-id-1",
					timeNow,
					timeNow,
					timeNow.Add(time.Hour*1),
					timeNow,
					`{"key":"value"}`,
				)

			mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, dut_id, device_id, device_address, device_type, owner_id, leased_time, released_time, expiration_time, last_updated_time, user_payload FROM "DeviceLeaseRecords" WHERE dut_id = $1 ORDER BY leased_time DESC, id DESC LIMIT $2`)).
				WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
				WillReturnRows(rows)

			req := &api.ListDeviceLeasesRequest{
				Id: &api.ListDeviceLeasesRequest_DutId{
					DutId: "test-dut-id",
				},
				PageSize: 100,
			}
			rsp, err := ListDeviceLeases(ctx, db, req)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, rsp.GetLeaseRecords(), should.HaveLength(1))
		})

		t.Run("ListDeviceLeases: valid request without user payload", func(t *ftt.Test) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()

			timeNow := time.Now()
			rows := sqlmock.NewRows([]string{
				"id",
				"dut_id",
				"device_id",
				"device_address",
				"device_type",
				"owner_id",
				"leased_time",
				"released_time",
				"expiration_time",
				"last_updated_time",
				"user_payload"}).
				AddRow(
					"test-lease-record-1",
					"test-dut-id",
					"test-device-1",
					"1.1.1.1:1",
					"DEVICE_TYPE_PHYSICAL",
					"test-owner-id-1",
					timeNow,
					timeNow,
					timeNow.Add(time.Hour*1),
					timeNow,
					nil,
				)

			mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, dut_id, device_id, device_address, device_type, owner_id, leased_time, released_time, expiration_time, last_updated_time, user_payload FROM "DeviceLeaseRecords" WHERE dut_id = $1 ORDER BY leased_time DESC, id DESC LIMIT $2`)).
				WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
				WillReturnRows(rows)

			req := &api.ListDeviceLeasesRequest{
				Id: &api.ListDeviceLeasesRequest_DutId{
					DutId: "test-dut-id",
				},
				PageSize: 100,
			}
			rsp, err := ListDeviceLeases(ctx, db, req)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, rsp.GetLeaseRecords(), should.HaveLength(1))
			assert.Loosely(t, rsp.GetLeaseRecords()[0].GetUserPayload(), should.BeEmpty)
		})
	})
}

func TestExtendLease(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ftt.Run("ExtendLease", t, func(t *ftt.Test) {
		t.Run("ExtendLease: valid request with user payload", func(t *ftt.Test) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()

			timeNow := time.Now()
			rows := sqlmock.NewRows([]string{
				"id",
				"idempotency_key",
				"dut_id",
				"device_id",
				"device_address",
				"device_type",
				"owner_id",
				"leased_time",
				"released_time",
				"expiration_time",
				"last_updated_time",
				"user_payload"}).
				AddRow(
					"test-lease-record-1",
					"fe20140c-b1aa-4953-90fc-d15677df0c6a",
					"test-dut-id",
					"test-device-1",
					"1.1.1.1:1",
					"DEVICE_TYPE_PHYSICAL",
					"test-owner-id-1",
					timeNow,
					time.Time{},
					timeNow.Add(time.Hour*1),
					timeNow,
					[]byte(`{"key":"value"}`),
				)

			mock.ExpectQuery(regexp.QuoteMeta(`
				SELECT
					id,
					idempotency_key,
					dut_id,
					device_id,
					device_address,
					device_type,
					owner_id,
					leased_time,
					released_time,
					expiration_time,
					last_updated_time,
					user_payload
				FROM "DeviceLeaseRecords"
				WHERE id=$1;`)).
				WithArgs("test-lease-record-1").
				WillReturnRows(rows)

			mock.ExpectBegin()
			mock.ExpectExec(regexp.QuoteMeta(`
				INSERT INTO "ExtendLeaseRequests" (id, lease_id, idempotency_key, extend_duration, request_time, expiration_time)
				VALUES ($1, $2, $3, $4, NOW(), $5);`)).
				WithArgs(sqlmock.AnyArg(), "test-lease-record-1", "idempotency-key", int64(600), sqlmock.AnyArg()).
				WillReturnResult(sqlmock.NewResult(1, 1))

			mock.ExpectExec(regexp.QuoteMeta(`
				UPDATE "DeviceLeaseRecords"
				SET expiration_time=COALESCE($2, expiration_time), last_updated_time=NOW(), user_payload=COALESCE($3, user_payload)
				WHERE id=$1;`)).
				WithArgs("test-lease-record-1", sqlmock.AnyArg(), []byte(`{"key":"new-value","new-key":"new-value"}`)).
				WillReturnResult(sqlmock.NewResult(1, 1))
			mock.ExpectCommit()

			req := &api.ExtendLeaseRequest{
				LeaseId: "test-lease-record-1",
				ExtendDuration: &durationpb.Duration{
					Seconds: 600,
				},
				IdempotencyKey: "idempotency-key",
				UserPayload: map[string]string{
					"key":     "new-value",
					"new-key": "new-value",
				},
			}

			rsp, err := ExtendLease(ctx, db, req)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, rsp.GetLeaseId(), should.Equal("test-lease-record-1"))
		})

		t.Run("ExtendLease: valid request without user payload", func(t *ftt.Test) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
			}
			defer func() {
				mock.ExpectClose()
				err = db.Close()
				if err != nil {
					t.Fatalf("failed to close db: %s", err)
				}
			}()

			timeNow := time.Now()
			rows := sqlmock.NewRows([]string{
				"id",
				"idempotency_key",
				"dut_id",
				"device_id",
				"device_address",
				"device_type",
				"owner_id",
				"leased_time",
				"released_time",
				"expiration_time",
				"last_updated_time",
				"user_payload"}).
				AddRow(
					"test-lease-record-1",
					"fe20140c-b1aa-4953-90fc-d15677df0c6a",
					"test-dut-id",
					"test-device-1",
					"1.1.1.1:1",
					"DEVICE_TYPE_PHYSICAL",
					"test-owner-id-1",
					timeNow,
					time.Time{},
					timeNow.Add(time.Hour*1),
					timeNow,
					nil,
				)

			mock.ExpectQuery(regexp.QuoteMeta(`
				SELECT
					id,
					idempotency_key,
					dut_id,
					device_id,
					device_address,
					device_type,
					owner_id,
					leased_time,
					released_time,
					expiration_time,
					last_updated_time,
					user_payload
				FROM "DeviceLeaseRecords"
				WHERE id=$1;`)).
				WithArgs("test-lease-record-1").
				WillReturnRows(rows)

			mock.ExpectBegin()
			mock.ExpectExec(regexp.QuoteMeta(`
				INSERT INTO "ExtendLeaseRequests" (id, lease_id, idempotency_key, extend_duration, request_time, expiration_time)
				VALUES ($1, $2, $3, $4, NOW(), $5);`)).
				WithArgs(sqlmock.AnyArg(), "test-lease-record-1", "idempotency-key", int64(600), sqlmock.AnyArg()).
				WillReturnResult(sqlmock.NewResult(1, 1))

			mock.ExpectExec(regexp.QuoteMeta(`
				UPDATE "DeviceLeaseRecords"
				SET expiration_time=COALESCE($2, expiration_time), last_updated_time=NOW(), user_payload=COALESCE($3, user_payload)
				WHERE id=$1;`)).
				WithArgs("test-lease-record-1", sqlmock.AnyArg(), []byte(`{"key":"new-value","new-key":"new-value"}`)).
				WillReturnResult(sqlmock.NewResult(1, 1))
			mock.ExpectCommit()

			req := &api.ExtendLeaseRequest{
				LeaseId: "test-lease-record-1",
				ExtendDuration: &durationpb.Duration{
					Seconds: 600,
				},
				IdempotencyKey: "idempotency-key",
				UserPayload: map[string]string{
					"key":     "new-value",
					"new-key": "new-value",
				},
			}

			rsp, err := ExtendLease(ctx, db, req)
			assert.Loosely(t, err, should.BeNil)
			assert.Loosely(t, rsp.GetLeaseId(), should.Equal("test-lease-record-1"))
		})
	})
}
