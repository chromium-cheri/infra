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

// calculateReductionPerformance returns human readable strings to represent the
// performance achieved by the compression algorithm. It takes in the
// uncompressed input size and the resulting compression size to calculate the
// scale of reduction.
func calculateReductionPerformance(inputSize, compressedSize int) (string, string, string) {
	// Calculate the performance statistics and format it into megabyte units.
	inputMB := float64(inputSize) / float64(1024) / float64(1024)
	inputSizeString := fmt.Sprintf("%.4fMB", inputMB)
	compressedSizeMB := float64(compressedSize) / float64(1024) / float64(1024)
	compressedSizeString := fmt.Sprintf("%.4fMB", compressedSizeMB)

	// Calculate the amount of achieved by the compression
	reduction := inputSize / compressedSize
	reductionString := fmt.Sprintf("%dX", reduction)

	return inputSizeString, compressedSizeString, reductionString
}

// Gzip uses the gzip package to compressed the given proto message. This
// function creates a new step to time and log the performance of the action.
func Gzip(ctx context.Context, m proto.Message) error {
	// Start a step in MILO UI.
	var err error
	step, ctx := build.StartStep(ctx, "gzip compression test")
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
	if err != nil {
		return err
	}
	defer gzipWriter.Close()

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

	inputSize, compressedSize, reduction := calculateReductionPerformance(len(data), len(buf.Bytes()))

	// Display performance stance to the step log.
	logTest := fmt.Sprintf("input size:\t%s\t\ngzip size:\t%s\nreduction:\t%s\n", inputSize, compressedSize, reduction)
	common.WriteStringToStepLog(ctx, step, logTest, "compression results")

	return nil
}

// Proto uses protobuf serialization to compress the given proto message. This
// function creates a new step to time and log the performance of the action.
func Proto(ctx context.Context, m proto.Message) error {
	// Start a step in MILO UI.
	var err error
	step, ctx := build.StartStep(ctx, "protobuf serialization test")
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

	inputSize, compressedSize, reduction := calculateReductionPerformance(len(data), len(serialBytes))

	// Display performance stance to the step log.
	logTest := fmt.Sprintf("input size:\t%s\t\nproto serial:\t%s\nreduction:\t%s\n", inputSize, compressedSize, reduction)
	common.WriteStringToStepLog(ctx, step, logTest, "compression results")

	return nil
}
