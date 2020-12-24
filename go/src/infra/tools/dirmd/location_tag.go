// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package dirmd

import (
	"fmt"

	"google.golang.org/protobuf/reflect/protoreflect"

	dirmdpb "infra/tools/dirmd/proto"

	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
)

func valueToString(f protoreflect.FieldDescriptor, v protoreflect.Value) string {
	switch f.FullName() {
	case "chrome.dir_metadata.Metadata.os":
		return dirmdpb.OS_name[int32(v.Enum())]
	case "chrome.dir_metadata.WPT.notify":
		return dirmdpb.Trinary_name[int32(v.Enum())]
	default:
		return v.String()
	}
}

func messageToTags(m protoreflect.Message, basePrefix string) []string {
	tags := make([]string, 0)

	m.Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		keyPrefix := fmt.Sprintf("%s%s_", basePrefix, f.Name())
		switch {
		case f.FullName() == "chrome.dir_metadata.Resultdb.tags":
			for i := 0; i < v.List().Len(); i++ {
				tags = append(tags, valueToString(f, v.List().Get(i)))
			}
		case f.Kind() == protoreflect.MessageKind:
			tags = append(tags, messageToTags(v.Message(), keyPrefix)...)
		default:
			tags = append(tags, fmt.Sprintf("%s%s:%s", basePrefix, f.Name(), valueToString(f, v)))
		}
		return true
	})
	return tags
}

// FromDirMD converts all dir metadata to test location tags.
func FromDirMD(repoKey, root string) (*sinkpb.LocationTags, error) {
	mapping, err := ReadMapping(root, dirmdpb.MappingForm_FULL)
	if err != nil {
		return nil, err
	}

	dirs := map[string]*sinkpb.LocationTags_Dir{}
	for _, d := range mapping.keysByLength() {
		dirs[d] = &sinkpb.LocationTags_Dir{
			Tags: messageToTags(mapping.Dirs[d].ProtoReflect(), ""),
		}
	}
	return &sinkpb.LocationTags{
		Repos: map[string]*sinkpb.LocationTags_Repo{
			repoKey: {
				Dirs: dirs,
			},
		},
	}, nil
}
