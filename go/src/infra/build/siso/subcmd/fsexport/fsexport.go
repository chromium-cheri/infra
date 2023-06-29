// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fsexport

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"google.golang.org/protobuf/encoding/prototext"

	"infra/build/siso/flags"
	"infra/build/siso/hashfs"
)

func Run(ctx context.Context, args []string) (err error) {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	var format string
	fs.StringVar(&format, "format", "json", "output format. json or prototext")
	err = fs.Parse(args)
	if err != nil {
		return err
	}
	if len(args) != 0 {
		fs.Usage()
		return fmt.Errorf("arguments provided but not expected")
	}

	err = os.Chdir(flags.WorkDir)
	if err != nil {
		return fmt.Errorf("failed to chdir %s: %v", flags.WorkDir, err)
	}

	st, err := hashfs.Load(ctx, flags.StateFile)
	if err != nil {
		return fmt.Errorf("failed to load %s: %v", flags.StateFile, err)
	}
	var buf []byte
	switch format {
	case "json":
		buf, err = json.MarshalIndent(st, "", " ")
	case "prototext":
		buf, err = prototext.MarshalOptions{
			Multiline: true,
			Indent:    " ",
		}.Marshal(st)
	default:
		return fmt.Errorf("unknown format %s", format)
	}
	if err != nil {
		return fmt.Errorf("marshal error: %v", err)
	}
	os.Stdout.Write(buf)
	return nil
}
