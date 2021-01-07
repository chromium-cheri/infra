// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package dirmd

import (
	"fmt"
	dirmdpb "infra/tools/dirmd/proto"

	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
)

// ToLocationTags converts all dir metadata to test location tags.
func ToLocationTags(mapping *Mapping) (*sinkpb.LocationTags_Repo, error) {
	dirs := map[string]*sinkpb.LocationTags_Dir{}
	for k, md := range mapping.Dirs {
		tags := make([]string, 0)

		if md.GetMonorail().GetComponent() != "" {
			tags = append(tags, fmt.Sprintf("monorail_component:%s", md.Monorail.Component))
		}

		if md.GetOs() != dirmdpb.OS_OS_UNSPECIFIED {
			tags = append(tags, fmt.Sprintf("os:%s", md.Os.String()))
		}

		if md.GetTeamEmail() != "" {
			tags = append(tags, fmt.Sprintf("team_email:%s", md.TeamEmail))
		}

		if len(md.GetResultdb().GetTags()) > 0 {
			tags = append(tags, md.Resultdb.Tags...)
		}

		dirs[k] = &sinkpb.LocationTags_Dir{
			Tags: tags,
		}
	}
	return &sinkpb.LocationTags_Repo{
		Dirs: dirs,
	}, nil
}
