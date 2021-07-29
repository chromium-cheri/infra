// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package filterexp

import exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"

func ValidateActionExpr(e *exprpb.Expr) error {
	_ = CallExpr(e)
	return nil
}
