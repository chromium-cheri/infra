// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/output/file"
	"infra/libs/lineconfig"
)

// 'outputFactory' for the Butler proxy output.
type fileOutputFactory struct {
	OutputDir string // The output directory.
	Prefix    string // The file prefix.
	Gzip      bool   // If True, gzip the output files.
}

func (f *fileOutputFactory) GetOption(ocf *OutputConfigFlag) lineconfig.Option {
	o := lineconfig.NewFlagOption("file", "Write stream outputs to files.", func() error {
		ocf.Factory = f
		return nil
	})

	o.Flags.StringVar(&f.OutputDir, "dir", "",
		"Specifies the output directory to use. Default is current working directory.")
	o.Flags.StringVar(&f.Prefix, "prefix", "",
		"The base filename to prepend. If none is supplied, one will be generated.")
	o.Flags.BoolVar(&f.Gzip, "gzip", false, "GZIP the output file.")
	return o
}

// Implements 'outputFactory.CreateOutput'
func (f *fileOutputFactory) CreateOutputProvider(c *BaseConfig) (output.MessageOutputProvider, error) {
	op := &file.OutputProvider{
		OutputDir: f.OutputDir,
		Prefix:    f.Prefix,
	}
	if f.Gzip {
		op.Compression = file.GzipCompression
	}
	return op, nil
}
