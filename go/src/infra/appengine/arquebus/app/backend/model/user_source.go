// Copyright 2019 The LUCI Authors.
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

package model

import (
	"context"

	"go.chromium.org/luci/common/logging"

	"infra/appengine/arquebus/app/config"
)

// UserSource represents a source to look for Monorail users to assign and/or
// cc to issues found.
type UserSource struct {
	Type UserSourceType
	// The format of Source varies depending on the Type.
	// TODO(crbug/849469) - put a link of doc for the full list of supported
	// types, query-params, and examples.
	Source string
}

// NewUserSourcesFromConfigs creates an array of UserSource objects based on
// the config.UserSource(s).
func NewUserSourcesFromConfigs(c context.Context, cfgs []*config.UserSource) []UserSource {
	sources := make([]UserSource, len(cfgs))
	for i, cfg := range cfgs {
		if rotation := cfg.GetRotation(); rotation != "" {
			sources[i].Type = UserSourceType_Rotation
			sources[i].Source = rotation
		} else if user := cfg.GetUser(); user != "" {
			sources[i].Type = UserSourceType_User
			sources[i].Source = user
		} else {
			sources[i].Type = UserSourceType_Unknown
			sources[i].Source = ""
			logging.Warningf(c, "Unknown Source Type: %s", cfg.String())
		}
	}
	return sources
}
