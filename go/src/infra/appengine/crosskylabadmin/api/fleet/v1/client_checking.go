// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fleet

import (
	"time"

	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/errors"
)

// BuiltNoEarlierThan checks if the client was not older than the required time.
func (c *ClientInfo) BuiltNoEarlierThan(requiredTime string) error {
	if requiredTime == "" {
		return nil
	}
	rt, err := time.Parse("2006-01-02 03:04:05 +0000 UTC", requiredTime)
	if err != nil {
		return errors.Annotate(err, "failed to get allowed earlist built time").Err()
	}

	bt, err := ptypes.Timestamp(c.GetBuiltTime())
	if err != nil {
		return errors.Annotate(err, "failed to get client built time").Err()
	}
	if bt.Before(rt) {
		return errors.Reason("The client was built on '%s', older than required '%s'", bt, rt).Err()
	}
	return nil
}
