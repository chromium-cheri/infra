// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

const Headings = new Map();

Headings.set(
  'Attachments', extractAttachmentsHeadings
);
Headings.set(
  'Blocked', extractBlockedHeadings
);
Headings.set(
  'BlockedOn', extractBlockedOnHeadings
);
Headings.set(
  'Blocking', extractBlockingHeadings
);
Headings.set(
  'Component', extractComponentHeadings
);
Headings.set(
  'Reporter', extractReporterHeadings
);
Headings.set(
  'Stars', extractStarsHeadings
);
Headings.set(
  'Status', extractStatusHeadings
);
Headings.set(
  'Type', extractTypeHeadings
);

// Extract headings functions
function extractAttachmentsHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    if (!axisHeadings.includes(issue.attachmentCount)) {
      axisHeadings.push(issue.attachmentCount);
    }
  }
  axisHeadings.sort(
    function(headerA, headerB) {
      return parseInt(headerA) - parseInt(headerB);
    });
  return axisHeadings;
}

function extractBlockedHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    if (!axisHeadings.includes('Yes') && issue.blockedOnIssueRefs) {
      axisHeadings.push('Yes');
    } else if (!axisHeadings.includes('No') && !issue.blockedOnIssueRefs) {
      axisHeadings.push('No');
    }
  }
  return axisHeadings.sort();
}

function extractBlockedOnHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    if (!issue.blockedOnIssueRefs && !axisHeadings.includes(
      '----')) {
      axisHeadings.push('----');
    } else {
      for (const blocked of issue.blockedOnIssueRefs) {
        const displayName = blocked.projectName + ':' + blocked.localId;
        if (!axisHeadings.includes(displayName)) {
          axisHeadings.push(displayName);
        }
      }
    }
  }
  axisHeadings.sort(
    function(headerA, headerB) {
      const resA = headerA.split(':');
      const resB = headerB.split(':');
      if (resA[0] != resB[0]) {
        return headerA - headerB;
      } else {
        return parseInt(headerA) - parseInt(headerB);
      }
    });
  return axisHeadings;
}

function extractBlockingHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    if (!issue.blockingIssueRefs && !axisHeadings.includes(
      '----')) {
      axisHeadings.push('----');
    } else {
      for (const blocking of issue.blockingIssueRefs) {
        const displayName = blocking.projectName + ':' + blocking.localId;
        if (!axisHeadings.includes(displayName)) {
          axisHeadings.push(displayName);
        }
      }
    }
  }
  axisHeadings.sort(
    function(headerA, headerB) {
      const resA = headerA.split(':');
      const resB = headerB.split(':');
      if (resA[0] != resB[0]) {
        return headerA - headerB;
      } else {
        return parseInt(headerA) - parseInt(headerB);
      }
    });
  return axisHeadings;
}

function extractComponentHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    if (!issue.componentRefs && !axisHeadings.includes(
      '----')) {
      axisHeadings.push('----');
    } else {
      for (const component of issue.componentRefs) {
        const displayName = component.path;
        if (!axisHeadings.includes(displayName)) {
          axisHeadings.push(displayName);
        }
      }
    }
  }
  return axisHeadings.sort();
}

function extractReporterHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    const reporter = issue.reporterRef.displayName;
    if (!axisHeadings.includes(reporter)) {
      axisHeadings.push(reporter);
    }
  }
  return axisHeadings.sort();
}

function extractStarsHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    const starCount = issue.starCount;
    if (!axisHeadings.includes(starCount)) {
      axisHeadings.push(starCount);
    }
  }
  axisHeadings.sort(
    function(headerA, headerB) {
      return parseInt(headerA) - parseInt(headerB);
    });
  return axisHeadings;
}

function extractStatusHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    const status = issue.statusRef.status;
    if (!axisHeadings.includes(status)) {
      axisHeadings.push(status);
    }
  }
  return axisHeadings.sort();
}

function extractTypeHeadings(issues, axisHeadings) {
  for (const issue of issues) {
    const labelRefs = issue.labelRefs;
    if (!labelRefs) {
      axisHeadings.push('---');
    } else {
      let typeFound = false;
      for (let i = 0; i < labelRefs.length; i++) {
        if (!axisHeadings.includes(labelRefs[i].label.substring(5)) &&
          labelRefs[i].label.includes('Type')) {
          axisHeadings.push(labelRefs[i].label.substring(5));
          typeFound = true;
        }
        if (i == labelRefs.length-1 && !typeFound &&
          !axisHeadings.includes('----')) {
          axisHeadings.push('----');
        }
      }
    }
  }
  return axisHeadings.sort();
}
export const extract = {Headings};
