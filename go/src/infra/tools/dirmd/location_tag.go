// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package dirmd

import (
	"fmt"
	dirmdpb "infra/tools/dirmd/proto"
	"strings"

	"go.chromium.org/luci/resultdb/pbutil"
	resultpb "go.chromium.org/luci/resultdb/proto/v1"
	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
)

func stringsToTags(strs []string) ([]*resultpb.StringPair, error) {
	tags := make([]*resultpb.StringPair, len(strs))
	for i, str := range strs {
		// Split the string by the first ":".
		parts := strings.SplitN(str, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("failed to convert to a tag")
		}
		tags[i] = &resultpb.StringPair{
			Key:   parts[0],
			Value: parts[1],
		}
	}
	return tags, nil
}

// ToLocationTags converts all dir metadata to test location tags.
func ToLocationTags(mapping *Mapping) (*sinkpb.LocationTags_Repo, error) {
	dirs := map[string]*sinkpb.LocationTags_Dir{}
	for k, md := range mapping.Dirs {
		tags := make([]*resultpb.StringPair, 0)

		if md.GetMonorail().GetComponent() != "" {
			tags = append(tags, pbutil.StringPair("monorail_component", md.Monorail.Component))
		}

		if md.GetOs() != dirmdpb.OS_OS_UNSPECIFIED {
			tags = append(tags, pbutil.StringPair("os", md.Os.String()))
		}

		if md.GetTeamEmail() != "" {
			tags = append(tags, pbutil.StringPair("team_email", md.TeamEmail))
		}

		if len(md.GetResultdb().GetTags()) > 0 {
			rTags, err := stringsToTags(md.Resultdb.Tags)
			if err != nil {
				return nil, err
			}
			tags = append(tags, rTags...)
		}

		dirs[k] = &sinkpb.LocationTags_Dir{
			Tags: tags,
		}
	}
	return &sinkpb.LocationTags_Repo{
		Dirs: dirs,
	}, nil
}
