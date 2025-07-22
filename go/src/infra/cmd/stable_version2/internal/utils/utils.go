// Copyright 2019 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"github.com/golang/protobuf/jsonpb"
)

// Unmarshaller is used to unmarshall all stable_version related data.
var (
	Unmarshaller = jsonpb.Unmarshaler{AllowUnknownFields: true}
)
