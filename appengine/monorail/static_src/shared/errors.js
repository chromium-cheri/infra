// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * Error thrown because of an incorrect input by a user. Should
 * be surfaced to the user in the UI when possible.
 */
export class UserInputError extends Error {
  /** @override */
  get name() {
    return 'UserInputError';
  }
}

/**
 * Error thrown because a resource name is incorrectly formatted.
 */
export class InvalidResourceNameError extends Error {
  /** @override */
  get name() {
    return 'InvalidResourceNameError';
  }
}
