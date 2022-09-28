// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import "infra/cros/karte/internal/idserialize"

type actionRangePersister struct {
	start                *idserialize.IDInfo
	stop                 *idserialize.IDInfo
	actionNameRangeQuery *ActionEntitiesQuery
}
