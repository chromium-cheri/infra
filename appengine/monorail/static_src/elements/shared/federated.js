// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * Logic for dealing with federated issue references.
 */


// Returns if shortlink is valid for any federated tracker.
export function isShortlinkValid(shortlink) {
  return FEDERATED_TRACKERS.some((tracker) => (
    tracker.isShortlinkValid(shortlink)
  ));
}

class FederatedIssueBase {
  /**
   * Returns whether a given shortlink is valid for a given tracker.
   *
   * @param {string} shortlink: a shortlink to an external tracker.
   *
   * @return {boolean}: Whether shortlink is valid for the tracker.
   */
  static isShortlinkValid(shortlink) {
    if (!(typeof shortlink === 'string')) {
      throw new Error('shortlink argument must be a string.');
    }
    return Boolean(shortlink.match(this.shortlinkRe));
  }
}

export class GoogleIssueTracker extends FederatedIssueBase {}
GoogleIssueTracker.shortlinkRe = /^b\/\d+$/;

// A list of singleton classes inheriting from FederatedIssueBase.
const FEDERATED_TRACKERS = [
  GoogleIssueTracker,
];
