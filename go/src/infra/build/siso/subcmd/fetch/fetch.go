// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package fetch is fetch subcommand to fetch data from CAS.
package fetch

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"google.golang.org/protobuf/proto"

	"infra/build/siso/auth/cred"
	"infra/build/siso/flags"
	"infra/build/siso/reapi"
	"infra/build/siso/reapi/digest"
	"infra/build/siso/reapi/merkletree/exporter"
)

const usage = `fetch contents from CAS.
Print contents to stdout, or extract in <dir> for -type dir-extract.

 $ siso fetch -project <project> -reapi_instnace <instnace> \
          [-type <type>] <digest> [<dir>]

<type> is
  raw: raw content
  command: command message in text proto format
  action: action message in text proto format
  dir: directory message in text proto format
  tree: tree message in text proto format
  dir-extract: extract to <dir>
`

func Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("metricscmp", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "%s\n", usage)
		fs.PrintDefaults()
	}
	var dataType string
	flag.StringVar(&dataType, "type", "raw", `data type. "raw", "command", "action", "dir", "tree", "dir-extract"`)
	err := fs.Parse(args)
	if err != nil {
		return err
	}
	if len(args) != 0 {
		fs.Usage()
		return fmt.Errorf("arguments provided but not expected")
	}

	var credential cred.Cred
	if flags.ProjectID == "" {
		return errors.New("project ID is not specified")
	}
	credential, err = cred.New(ctx, false)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return fmt.Errorf("no digest: %w", flag.ErrHelp)
	}
	d, err := digest.Parse(args[0])
	if err != nil {
		return err
	}
	client, err := reapi.New(ctx, credential)
	if err != nil {
		return err
	}
	defer client.Close()

	var pmsg proto.Message
	switch dataType {
	case "raw":
	case "command":
		pmsg = &rpb.Command{}
	case "action":
		pmsg = &rpb.Action{}
	case "dir":
		pmsg = &rpb.Directory{}
	case "tree":
		pmsg = &rpb.Tree{}
	case "dir-extract":
		dir := "."
		if len(args) > 1 {
			dir = args[1]
		}
		fmt.Printf("extract %s to %s\n", d, dir)
		exporter := exporter.New(client)
		err := exporter.Export(ctx, dir, d)
		if err != nil {
			return err
		}
		return nil
	default:
		return fmt.Errorf("unknown type %s - supported types are raw, command, action, dir, tree, dir-extract", dataType)
	}
	b, err := client.Get(ctx, d, d.String())
	if err != nil {
		return err
	}
	if pmsg == nil {
		_, err = os.Stdout.Write(b)
		if err != nil {
			return err
		}
		return nil
	}
	err = proto.Unmarshal(b, pmsg)
	if err != nil {
		return fmt.Errorf("failed to unmarshal %s as %T: %v", d, pmsg, err)
	}
	fmt.Println(pmsg)
	return nil
}
