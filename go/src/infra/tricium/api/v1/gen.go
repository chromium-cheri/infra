// Copyright 2016 The Chromium Authors. All rights reserved.  Use of this source
// code is governed by a BSD-style license that can be found in the LICENSE
// file.

package tricium

// To generate the .pb.go files, run `go generate`
// in this directory. This assumes that the below
// tools (cproto, proto-gae) are in $PATH.

//go:generate cproto
//go:generate proto-gae -type ProjectConfig -type ServiceConfig -type Acl
