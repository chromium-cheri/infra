// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fsimport

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/encoding/prototext"

	"infra/build/siso/flags"
	"infra/build/siso/hashfs"
	pb "infra/build/siso/hashfs/proto"
)

func Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	var format string
	fs.StringVar(&format, "format", "json", "input format. json or prototext")
	err := fs.Parse(args)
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

	buf, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fmt.Errorf("failed to read from stdin: %v", err)
	}

	st := &pb.State{}
	switch format {
	case "json":
		err = json.Unmarshal(buf, st)
	case "prototext":
		err = prototext.Unmarshal(buf, st)
	default:
		return fmt.Errorf("unknown format %s", format)
	}
	if err != nil {
		return fmt.Errorf("unmarshal error: %v", err)
	}
	os.Remove(".siso_last_targets")
	err = hashfs.Save(ctx, flags.StateFile, st)
	if err != nil {
		return fmt.Errorf("failed to save %s: %v", flags.StateFile, err)
	}

	return nil
}
