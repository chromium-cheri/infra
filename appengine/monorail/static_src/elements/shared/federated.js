// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * Logic for dealing with federated issue references.
 */

export class GoogleIssueTracker {
  /**
   * Check if the token is expired.
   * @param {string} shortlink: the expiration time of the token.
   *
   * @returns boolean: Whether shortlink is a valid Google IssueTracker link.
   */
  static isShortlinkValid(shortlink) {
    if (!(typeof shortlink === 'string')) {
      throw new Error('shortlink argument must be a string.');
    }
    return Boolean(shortlink.match(/^b\/\d+$/));
  }
}
