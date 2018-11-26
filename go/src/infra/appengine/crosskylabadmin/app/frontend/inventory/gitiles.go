// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package inventory

import (
	"archive/tar"
	"bytes"
	"infra/libs/skylab/inventory"
	"io"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/proto/gitiles"
	"golang.org/x/net/context"
)

func fetchLabInventory(ctx context.Context, gc gitiles.GitilesClient) (*inventory.Lab, error) {
	lData, err := fetchLabInventoryData(ctx, gc)
	if err != nil {
		return nil, err
	}
	return parseInventoryData(lData)
}

func fetchLabInventoryData(ctx context.Context, gc gitiles.GitilesClient) (string, error) {
	req := &gitiles.ArchiveRequest{
		Project: inventoryProject,
		Ref:     inventoryBranch,
		Format:  gitiles.ArchiveRequest_GZIP,
	}
	a, err := gc.Archive(ctx, req)
	if err != nil {
		return "", errors.Annotate(err, "obtain gitiles archive").Err()
	}
	// takes ownership of a, so protect against unintentional use of below.
	abuf := bytes.NewBuffer(a.Contents)
	a = nil

	tr := tar.NewReader(abuf)
	for {
		h, err := tr.Next()
		switch {
		case err == io.EOF:
			return "", errors.New("lab inventory data not found in gitiles archive")
		case err != nil:
			return "", errors.Annotate(err, "read gitiles archive").Err()
		default:
			// good case
		}
		if h.Name != labInventoryPath {
			continue
		}

		lData := make([]byte, h.Size)
		n, err := tr.Read(lData)
		if err == io.EOF {
			return string(lData[:n]), nil
		} else {
			return "", errors.Annotate(err, "extract inventory archive").Err()
		}
	}
	return "", errors.New("unreachable code")
}

func parseInventoryData(data string) (*inventory.Lab, error) {
	lab := inventory.Lab{}
	if err := proto.UnmarshalText(data, &lab); err != nil {
		return nil, errors.Annotate(err, "load lab inventory").Err()
	}
	return &lab, nil
}
