// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cli

import (
	"context"
  "io/ioutil"
  "path/filepath"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"
  "google.golang.org/protobuf/encoding/prototext"
  "google.golang.org/protobuf/proto"

	"infra/tools/dirmd"
	dirmdpb "infra/tools/dirmd/proto"
)

func cmdMigrate() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `migrate FILE1 [FILE2...]`,
		ShortDesc: "migrate metadata in the given OWNERS files",
		LongDesc: text.Doc(`
			Migrate metadata in the given OWNERS files.

      Move metadata in OWNERS files to DIR_METADATA files in the given target
      directories.
		`),
		CommandRun: func() subcommands.CommandRun {
			return &migrateRun{}
		},
	}
}

type migrateRun struct {
	baseCommandRun
}

func (r *migrateRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, r, env)
	return r.done(ctx, r.run(ctx, args))
}

func (r *migrateRun) run(ctx context.Context, ownersFiles []string) error {
  for _, ownersPath := range ownersFiles {
    dir := filepath.Dir(ownersPath)
    md, owners, err := dirmd.ReadOwners(dir)
    if err != nil {
      return err
    }
    if proto.Equal(md, &dirmdpb.Metadata{}) {
      continue
    }
    if err = ioutil.WriteFile(filepath.Join(dir, dirmd.Filename), []byte(prototext.Format(md)), 0644); err != nil {
      return err
    }
    if err = ioutil.WriteFile(ownersPath, []byte(owners), 0644); err != nil {
      return err
    }
  }

  return nil
}
