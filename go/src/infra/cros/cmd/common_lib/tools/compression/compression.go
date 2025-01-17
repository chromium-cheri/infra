// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package compression implements various compression methods.
package compression

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
)

// Gzip uses the gzip package to compressed the given proto message. This
// function creates a new step to time and log the performance of the action.
func Gzip(ctx context.Context, m proto.Message) error {
	// Start a step in MILO UI.
	var err error
	step, ctx := build.StartStep(ctx, fmt.Sprintf("gzip compression test"))
	defer func() { step.End(err) }()

	// Marshal the proto message to a json formatted byte array. Uses default
	// options so no pretty printing reducing on whitespace characters.
	data, err := protojson.Marshal(m)
	if err != nil {
		return err
	}

	// Create a gzip write which will perform the compression.
	// gzip.BestCompression is used to trade off better compression for
	// performance. This can be removed for default options or changed to
	// whichever flag is needed.
	var buf bytes.Buffer
	gzipWriter, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	defer gzipWriter.Close()
	if err != nil {
		return err
	}

	// Compress the data.
	_, err = gzipWriter.Write(data)
	if err != nil {
		return err
	}
	// Close the writer to flush the data to the bytes buffer.
	err = gzipWriter.Close()
	if err != nil {
		return err
	}

	// Calculate the performance statistics and format it into megabyte units.
	inputSize := float64(len(data)) / float64(1024) / float64(1024)
	inputSizeString := fmt.Sprintf("%.4fMB", inputSize)
	gzipSize := float64(len(buf.Bytes())) / float64(1024) / float64(1024)
	gzipSizeString := fmt.Sprintf("%.4fMB", gzipSize)

	// Calculate the amount of achieved by the compression
	reduction := len(data) / len(buf.Bytes())

	// Display performance stance to the step log.
	logTest := fmt.Sprintf("input size:\t%s\t\ngzip size:\t%s\nreduction:\t%dX\n", inputSizeString, gzipSizeString, reduction)
	common.WriteStringToStepLog(ctx, step, logTest, "compression results")

	return nil
}

// Proto uses protobuf serialization to compress the given proto message. This
// function creates a new step to time and log the performance of the action.
func Proto(ctx context.Context, m proto.Message) error {
	// Start a step in MILO UI.
	var err error
	step, ctx := build.StartStep(ctx, fmt.Sprintf("protobuf serialization test"))
	defer func() { step.End(err) }()

	// Marshal the proto message to a json formatted byte array. Uses default
	// options so no pretty printing reducing on whitespace characters. This
	// will be used to estimate the relative size of the data when calculating
	// the performance of the compression.
	data, err := protojson.Marshal(m)
	if err != nil {
		return err
	}

	// Serialize the protobuf message.
	serialBytes, err := proto.Marshal(m)
	if err != nil {
		return err
	}

	// Calculate the performance statistics and format it into megabyte units.
	inputSize := float64(len(data)) / float64(1024) / float64(1024)
	inputSizeString := fmt.Sprintf("%.4fMB", inputSize)
	serialSize := float64(len(serialBytes)) / float64(1024) / float64(1024)
	serialSizeString := fmt.Sprintf("%.4fMB", serialSize)

	// Calculate the amount of achieved by the compression
	reduction := len(data) / len(serialBytes)

	// Display performance stance to the step log.
	logTest := fmt.Sprintf("input size:\t%s\t\nproto serial:\t%s\nreduction:\t%dX\n", inputSizeString, serialSizeString, reduction)
	common.WriteStringToStepLog(ctx, step, logTest, "compression results")

	return nil
}
