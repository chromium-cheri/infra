// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package coveragerules

import (
	"context"
	"encoding/json"
	"fmt"
	"infra/cros/internal/git"
	"io/fs"
	"os"
	"path/filepath"

	"cloud.google.com/go/bigquery"
	desc "github.com/golang/protobuf/protoc-gen-go/descriptor"
	testpb "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/google/descutil"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

func getAllFileDescriptorProtos(descriptor protoreflect.MessageDescriptor) []*descriptorpb.FileDescriptorProto {
	fdps := make([]*descriptorpb.FileDescriptorProto, 0)
	fdps = append(fdps, protodesc.ToFileDescriptorProto(descriptor.ParentFile()))

	for i := 0; i < descriptor.Fields().Len(); i += 1 {
		fieldDesc := descriptor.Fields().Get(i)
		if fieldDesc.Message() != nil {
			fdps = append(fdps, getAllFileDescriptorProtos(fieldDesc.Message())...)
		}
	}

	return fdps
}

func GenerateCoverageRuleBqRowSchema() (bigquery.Schema, error) {
	fdset := &desc.FileDescriptorSet{
		File: getAllFileDescriptorProtos((&testpb.CoverageRuleBqRow{}).ProtoReflect().Descriptor()),
	}

	conv := bq.SchemaConverter{
		Desc:           fdset,
		SourceCodeInfo: make(map[*desc.FileDescriptorProto]bq.SourceCodeInfoMap, len(fdset.File)),
	}

	var err error
	for _, f := range fdset.File {
		conv.SourceCodeInfo[f], err = descutil.IndexSourceCodeInfo(f)
		if err != nil {
			return nil, errors.Annotate(err, "failed to index source code info in file %q", f.GetName()).Err()
		}
	}

	schema, _, err := conv.Schema("chromiumos.test.api.CoverageRuleBqRow")
	return schema, err
}

// ReadGenerated finds all files under dir, and parses the contents of each into
// a CoverageRuleBqRow. Every file in dir is assumed to be a JSON list of
// CoverageRule jsonprotos (note that there is no proto message representing a
// list of CoverageRules, i.e. the generated files should not actually be valid
// jsonproto, but they should be a JSON list of valid jsonproto). If any file in
// dir isn't a list of CoverageRules, an error is returned.
//
// dir must be in a git repo. This function will determine the host and project
// of the repo and the repo-relative path of each file.
func ReadGenerated(ctx context.Context, dir string) ([]*testpb.CoverageRuleBqRow, error) {
	host, project, err := git.GetRemoteHostAndProject(dir)
	if err != nil {
		return nil, err
	}

	rows := make([]*testpb.CoverageRuleBqRow, 0)
	if err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		logging.Infof(ctx, "parsing CoverageRules from %s", path)

		repoRelativePath, err := git.GetRepoRelativePath(dir, path)
		if err != nil {
			return err
		}

		bytes, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// First parse the file as a list of raw JSON objects, so we can use
		// protojson to unmarshal each object (which should be a CoverageRule)
		// later.
		unparsedRules := make([]json.RawMessage, 0)
		if err = json.Unmarshal(bytes, &unparsedRules); err != nil {
			return fmt.Errorf("failed to unmarshal JSON in %s: %w", path, err)
		}

		for _, unparsedRule := range unparsedRules {
			rule := &testpb.CoverageRule{}
			if err := protojson.Unmarshal(unparsedRule, rule); err != nil {
				return err
			}

			rows = append(rows, &testpb.CoverageRuleBqRow{
				Host:         host,
				Project:      project,
				Path:         repoRelativePath,
				CoverageRule: rule,
			})
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return rows, nil
}
