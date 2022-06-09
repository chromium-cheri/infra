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

package frontend

import (
	"context"
	"time"

	"infra/qscheduler/service/app/config"
)

// get the config-defined handler timeout if it exists, or 0.
func getHandlerTimeout(ctx context.Context) (ret time.Duration) {
	// Our GCLB has a 30s timeout, so set the default to 29s
	ret = 29 * time.Second
	if ht := config.Get(ctx).GetQuotaScheduler().GetHandlerTimeout().AsDuration(); ht > 0 && ht < ret {
		ret = ht
	}
	return
}
