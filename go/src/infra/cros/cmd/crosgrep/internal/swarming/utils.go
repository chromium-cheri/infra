// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"strings"
	"text/template"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/crosgrep/internal/swarming/logging"
)

// BqRow is an alias for the type of a bigquery row.
// We use a map for a bqRow instead of a []bigquery.Value so that
// individual records with a result set retain the name of the column.
type bqRow = map[string]bigquery.Value

// TmplPreamble contains definitions that will be used in SQL templates such as `
// A literal ` cannot appear in a raw string.
const tmplPreamble = "{{$tick := \"`\"}}"

// TemplateOrPanic is a helper function that creates a template or panics.
func templateOrPanic(name string, body string) *template.Template {

	return template.Must(template.New(name).Parse(body))
}

// TemplateToString converts a template and its arguments to a string or fails
// if it cannot.
func templateToString(tmpl *template.Template, input interface{}) (string, error) {
	out := &bytes.Buffer{}
	if err := tmpl.Execute(out, input); err != nil {
		return "", err
	}
	return out.String(), nil
}

// GetRowIterator returns a row iterator from a sql query.
func getRowIterator(ctx context.Context, client *bigquery.Client, sql string) (*bigquery.RowIterator, error) {
	logging.Debugf("GetRowIterator %s\n", strings.ReplaceAll(sql, "\n", "\t"))
	q := client.Query(sql)
	it, err := q.Read(ctx)
	return it, errors.Annotate(err, "get iterator").Err()
}

// ToBotName adds a crossk- prefix if one does not already exist.
func toBotName(s string) string {
	if strings.HasPrefix(s, "crossk-") {
		return s
	}
	return fmt.Sprintf("crossk-%s", s)
}

// extractResultProperties extracts a result proto from a zlib compressed base-64
// encoded blob that is stored in bigquery.
func extractResultProperties(msg string) (*skylab_test_runner.Result, error) {
	msg = strings.TrimSpace(msg)
	data, err := base64.StdEncoding.DecodeString(msg)
	if err != nil {
		return nil, errors.Annotate(err, "decode base64").Err()
	}
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, errors.Annotate(err, "zlib").Err()
	}
	uncompressed, err := ioutil.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	result := &skylab_test_runner.Result{}
	if err := proto.Unmarshal(uncompressed, result); err != nil {
		return nil, errors.Annotate(err, "unmarshal").Err()
	}
	return result, nil
}
