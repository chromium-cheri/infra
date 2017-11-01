// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package eventupload is a library for streaming events to BigQuery.
package eventupload

import (
	"math"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"golang.org/x/net/context"
)

// ID is the global InsertIDGenerator
var ID InsertIDGenerator

const insertLimit = 10000

// EventUploader is an interface for types which implement a Put method. It
// exists for the purpose of mocking Uploader in tests.
type EventUploader interface {
	Put(ctx context.Context, src interface{}) error
}

// Uploader contains the necessary data for streaming data to BigQuery.
type Uploader struct {
	*bigquery.Uploader
	// Uploader is bound to a specific table. DatasetID and Table ID are
	// provided for reference.
	DatasetID string
	TableID   string
	// UploadsMetricName is a string used to create a tsmon Counter metric
	// for event upload attempts via Put, e.g.
	// "/chrome/infra/commit_queue/events/count". If unset, no metric will
	// be created.
	UploadsMetricName string
	// uploads is the Counter metric described by UploadsMetricName. It
	// contains a field "status" set to either "success" or "failure."
	uploads        metric.Counter
	initMetricOnce sync.Once
}

// Row implements bigquery.ValueSaver
type Row struct {
	proto.Message // embedded
}

// Save is used by bigquery.Uploader.Put when inserting values into a table.
func (r *Row) Save() (row map[string]bigquery.Value, insertID string, err error) {
	// GetProperties expects a Type with Kind Struct, not Ptr
	m := reflect.Indirect(reflect.ValueOf(r.Message))
	sp := proto.GetProperties(m.Type())
	row = map[string]bigquery.Value{}
	for _, p := range sp.Prop {
		row[p.Name] = bigquery.Value(m.FieldByName(p.Name))
	}
	insertID = ID.Generate()
	return
}

// NewUploader constructs a new Uploader struct.
//
// DatasetID and TableID are provided to the BigQuery client to
// gain access to a particular table.
//
// You may want to change the default configuration of the bigquery.Uploader.
// Check the documentation for more details.
//
// Set UploadsMetricName on the resulting Uploader to use the default counter
// metric.
func NewUploader(ctx context.Context, c *bigquery.Client, datasetID, tableID string) *Uploader {
	return &Uploader{
		DatasetID: datasetID,
		TableID:   tableID,
		Uploader:  c.Dataset(datasetID).Table(tableID).Uploader(),
	}
}

func (u *Uploader) getCounter(ctx context.Context) metric.Counter {
	u.initMetricOnce.Do(func() {
		if u.UploadsMetricName != "" {
			desc := "Upload attempts; status is 'success' or 'failure'"
			field := field.String("status")
			u.uploads = metric.NewCounterIn(ctx, u.UploadsMetricName, desc, nil, field)
		}
	})
	return u.uploads
}

func (u *Uploader) updateUploads(ctx context.Context, count int64, status string) {
	uploads := u.getCounter(ctx)
	if uploads == nil || count == 0 {
		return
	}
	err := uploads.Add(ctx, count, status)
	if err != nil {
		logging.WithError(err).Errorf(ctx, "eventupload: metric.Counter.Add failed")
	}
}

// Put uploads one or more rows to the BigQuery service. src is expected to
// be a struct (or a pointer to a struct) matching the schema in Uploader, or a
// slice containing such values. Put takes care of adding InsertIDs, used by
// BigQuery to deduplicate rows.
//
// If any rows do now match one of the expected types, Put will not attempt to
// upload any rows and returns an InvalidTypeError.
//
// Put returns a PutMultiError if one or more rows failed to be uploaded.
// The PutMultiError contains a RowInsertionError for each failed row.
//
// Put will retry on temporary errors. If the error persists, the call will
// run indefinitely. Because of this, if ctx does not have a timeout, Put will
// add one.
//
// See bigquery documentation and source code for detailed information on how
// struct values are mapped to rows.
func (u *Uploader) Put(ctx context.Context, src interface{}) error {
	if _, ok := ctx.Deadline(); !ok {
		var c context.CancelFunc
		ctx, c = context.WithTimeout(ctx, time.Minute)
		defer c()
	}
	rows, err := rowsFromSrc(src)
	if err != nil {
		return err
	}
	for _, rowSet := range batch(rows, insertLimit) {
		var failed int
		err = u.Uploader.Put(ctx, rowSet)
		if err != nil {
			logging.WithError(err).Errorf(ctx, "eventupload: Uploader.Put failed")
			if merr, ok := err.(bigquery.PutMultiError); ok {
				if failed = len(merr); failed > len(rowSet) {
					logging.Errorf(ctx, "eventupload: %v failures trying to insert %v rows", failed, len(rowSet))
				}
			} else {
				failed = len(rowSet)
			}
			u.updateUploads(ctx, int64(failed), "failure")
		}
		succeeded := len(rowSet) - failed
		u.updateUploads(ctx, int64(succeeded), "success")
		if err != nil {
			return err
		}
	}
	return nil
}

func batch(rows []*Row, insertLimit int) [][]*Row {
	rowSetsLen := int(math.Ceil(float64(len(rows) / insertLimit)))
	rowSets := make([][]*Row, 0, rowSetsLen)
	for len(rows) > 0 {
		batch := rows
		if len(batch) > insertLimit {
			batch = batch[:insertLimit]
		}
		rowSets = append(rowSets, batch)
		rows = rows[len(batch):]
	}
	return rowSets
}

// rowsFromSrc accepts pointers to structs which implement proto.Message,
// and slices of this type. It does all necessary conversion and validation to
// return a slice of Row pointers. Row implements bigquery.ValueSaver and can be
// used with bigquery.Uploader.Put().
func rowsFromSrc(src interface{}) ([]*Row, error) {
	messageFromVal := func(v reflect.Value) (proto.Message, error) {
		m, ok := v.Interface().(proto.Message)
		if !ok {
			return nil, errors.Reason("could not convert value %v to proto.Message", v).Err()
		}
		return m, nil
	}

	messagesFromSrc := func(src interface{}) ([]proto.Message, error) {
		var messages []proto.Message
		srcV := reflect.ValueOf(src)
		if srcV.Kind() == reflect.Slice {
			messages = make([]proto.Message, srcV.Len())
			for i := 0; i < len(messages); i++ {
				m, err := messageFromVal(srcV.Index(i))
				if err != nil {
					return nil, err
				}
				messages[i] = m
			}
		} else {
			m, err := messageFromVal(srcV)
			if err != nil {
				return nil, err
			}
			messages = []proto.Message{m}
		}
		return messages, nil
	}

	messages, err := messagesFromSrc(src)
	if err != nil {
		return nil, err
	}
	rows := make([]*Row, len(messages))
	for i, m := range messages {
		rows[i] = &Row{m}
	}
	return rows, nil
}

// BatchUploader contains the necessary data for asynchronously sending batches
// of event row data to BigQuery.
type BatchUploader struct {
	u        EventUploader
	stopc    chan struct{}
	stoppedc chan struct{}

	mu      sync.Mutex
	pending []interface{}
	closed  int32
}

// NewBatchUploader constructs a new BatchUploader, which may optionally be
// further configured by setting its exported fields before the first call to
// Stage. Its Close method should be called when it is no longer needed.
//
// ctx is used by a goroutine, started when a BatchUploader is created by
// NewBatchUploader, that periodically uploads events. ctx should not be
// cancelled as a means of closing the BatchUploader, because it is needed for
// uploading buffered events. Instead, the client must call Close() on the
// BatchUploader. If ctx is cancelled before calling Close(), the goroutine will
// panic.
//
// Uploader implements EventUploader.
//
// c is a channel used by BatchUploader to prompt event upload. A
// <-chan time.Time with a ticker can be constructed with
// time.NewTicker(time.Duration).C. If left unset, the default upload
// interval is one minute.
func NewBatchUploader(ctx context.Context, u EventUploader, c <-chan time.Time) (*BatchUploader, error) {
	bu := &BatchUploader{
		u:        u,
		stopc:    make(chan struct{}),
		stoppedc: make(chan struct{}),
	}

	var ticker *time.Ticker
	if c == nil {
		ticker = time.NewTicker(time.Minute)
		c = ticker.C
	}

	go func() {
		if ticker != nil {
			defer ticker.Stop()
		}
		defer close(bu.stoppedc)
		for {
			select {
			case <-ctx.Done():
				panic("Context was closed before calling Close() on BatchUploader")
			case <-bu.stopc:
				// Final upload.
				bu.upload(ctx)
				return
			case <-c:
				bu.upload(ctx)
			}
		}
	}()

	return bu, nil
}

// Stage stages one or more rows for sending to BigQuery. src is expected to
// be a struct matching the schema in Uploader, or a slice containing
// such structs. Stage returns immediately and batches of rows will be sent to
// BigQuery at regular intervals.
//
// Stage will spawn another goroutine that manages uploads, if it hasn't been
// started already. That routine depends on ctx, so be aware that if ctx is
// cancelled immediately after calling Stage, those events will not be uploaded.
func (bu *BatchUploader) Stage(src interface{}) {
	if bu.isClosed() {
		panic("Stage called on closed BatchUploader")
	}

	bu.mu.Lock()
	defer bu.mu.Unlock()

	switch reflect.ValueOf(src).Kind() {
	case reflect.Slice:
		v := reflect.ValueOf(src)
		for i := 0; i < v.Len(); i++ {
			bu.pending = append(bu.pending, v.Index(i).Interface())
		}
	case reflect.Struct:
		bu.pending = append(bu.pending, src)
	}
}

// upload streams a batch of event rows to BigQuery. Put takes care of retrying,
// so if it returns an error there is either an issue with the data it is trying
// to upload, or BigQuery itself is experiencing a failure. So, we don't retry.
func (bu *BatchUploader) upload(ctx context.Context) {
	bu.mu.Lock()
	pending := bu.pending
	bu.pending = nil
	bu.mu.Unlock()

	if len(pending) == 0 {
		return
	}

	_ = bu.u.Put(ctx, pending)
}

// Close flushes any pending event rows and releases any resources held by the
// uploader. Close should be called when the BatchUploader is no longer needed.
func (bu *BatchUploader) Close() {
	if atomic.CompareAndSwapInt32(&bu.closed, 0, 1) {
		close(bu.stopc)
		<-bu.stoppedc
	}
}

func (bu *BatchUploader) isClosed() bool {
	return atomic.LoadInt32(&bu.closed) == 1
}
