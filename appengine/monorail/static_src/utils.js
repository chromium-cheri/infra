// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// constant value for required redirect project
const redirectProject = Object.freeze([]);

/**
 * Generate the url link for issue in project.
 * @param {string} projectName Name of the project.
 */
export function generateProjectIssueURL(projectName) {
  const queryString = window.location.search
  const urlParams = new URLSearchParams(queryString);
  const noRedirect = urlParams.get('no_tracker_redirect') === 1
  if (!noRedirect && redirectProject.includes(projectName)) {
      return ('https://bugs.chromium.org/p/' 
      + projectName + '/issues' + queryString);
  }
  return '/p/' + projectName + '/issues' + queryString;
}