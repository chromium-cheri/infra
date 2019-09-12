// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * Logic for dealing with federated issue references.
 */

import loadGapi from './gapi-loader';

const GOOGLE_ISSUE_TRACKER_REGEX = /^b\/\d+$/;

// Returns if shortlink is valid for any federated tracker.
export function isShortlinkValid(shortlink) {
  return FEDERATED_TRACKERS.some((TrackerClass) => {
    try {
      return new TrackerClass(shortlink);
    } catch (e) {
      if (e instanceof FederatedIssueError) {
        return false;
      } else {
        throw e;
      }
    }
  });
}

// Returns a issue instance for the first matching tracker.
export function fromShortlink(shortlink) {
  for (const key in FEDERATED_TRACKERS) {
    if (FEDERATED_TRACKERS.hasOwnProperty(key)) {
      const TrackerClass = FEDERATED_TRACKERS[key];
      try {
        return new TrackerClass(shortlink);
      } catch (e) {
        if (e instanceof FederatedIssueError) {
          continue;
        } else {
          throw e;
        }
      }
    }
  }
  return null;
}

// FederatedIssue is an abstract class for representing one federated issue.
// Each supported tracker should subclass this class.
class FederatedIssue {
  constructor(shortlink) {
    if (!this.isShortlinkValid(shortlink)) {
      throw new FederatedIssueError(`Invalid tracker shortlink: ${shortlink}`);
    }
    this.shortlink = shortlink;
  }

  // isShortlinkValid returns whether a given shortlink is valid.
  isShortlinkValid(shortlink) {
    if (!(typeof shortlink === 'string')) {
      throw new FederatedIssueError('shortlink argument must be a string.');
    }
    return Boolean(shortlink.match(this.shortlinkRe()));
  }

  // shortlinkRe returns the regex used to validate shortlinks.
  shortlinkRe() {
    throw new Error('Not implemented.');
  }

  // toURL returns the URL to this issue.
  toURL() {
    throw new Error('Not implemented.');
  }

  // isOpen returns a Promise that resolves either true or false.
  async isOpen() {
    throw new Error('Not implemented.');
  }
}

export class GoogleIssueTrackerIssue extends FederatedIssue {
  constructor(shortlink) {
    super(shortlink);
    this.issueID = Number(shortlink.substr(2));

    // Pre-emptively load gapi.js so it's available when we need to fetch
    // issue data.
    loadGapi();
  }

  shortlinkRe() {
    return GOOGLE_ISSUE_TRACKER_REGEX;
  }

  toURL() {
    return `https://issuetracker.google.com/issues/${this.issueID}`;
  }

  async isOpen() {
    console.log('isOpen(): called, awaiting loadGapi')
    const userProfile = await loadGapi();
    console.log('isOpen(): loadGapi returned, profile:', userProfile)

    if (!userProfile) {
      console.log('isOpen(): no profile, failing open')
      return true;
    }

    // DEBUGGING DEBUGGING
    const res = await loadGoogleIssueTrackerIssue(this.issueID);
    console.log('isOpen(): response', res);
    if (!res || !res.result) {
      // Failing open.
      return true;
    }

    // Open issues will not have a `resolvedTime`.
    return !Boolean(res.result.resolvedTime)
  }
}

// TODO(CL): Integrate into a UI button.
window.__doGapiAuth = function () {
  //gapi.auth.authorize({client_id: CLIENT_ID, scope: SCOPES, immediate: false},
  //  handleAuthResult);
  const auth = gapi.auth2.getAuthInstance();
  const isSignedIn = auth.currentUser.get().isSignedIn();
  if (!isSignedIn) {
    auth.signIn();

    console.log('NEW auth state', auth.currentUser.get().isSignedIn())
  }
};

var ISSUE_TRACKER_QA_API_ROOT = 'https://test-issuetracker.corp.googleapis.com';
var DISCOVERY_PATH = '/$discovery/rest';
var ISSUE_TRACKER_API_VERSION = 'v1';

window.loadGoogleIssueTrackerIssue = function (bugID) {
  return new Promise(function(resolve, reject) {
    /*
    const auth = gapi.auth2.getAuthInstance();
    console.log('loadGoogleIssueTrackerIssue: uh hey', auth)
    const isSignedIn = auth.currentUser.get().isSignedIn();
    console.log('isSignedIn', auth.currentUser.get().isSignedIn())
    if (!isSignedIn) {
      console.log('not signed in, exiting.')
      return;
    }
    */

    console.log('attempting to load issue...', bugID)

    const url = ISSUE_TRACKER_QA_API_ROOT + DISCOVERY_PATH;
    const version = ISSUE_TRACKER_API_VERSION;

    gapi.client.load(url, version, () => {
      console.log('gapi client loaded')
      const request = gapi.client.corp_issuetracker.issues.get({
        'issueId': bugID,
      });
      request.execute((response) => {
        console.log('got response:', response)

        resolve(response);
      });
    });
  });
}


class FederatedIssueError extends Error {}

// A list of supported tracker classes.
const FEDERATED_TRACKERS = [
  GoogleIssueTrackerIssue,
];
