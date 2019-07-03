// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

const gridHeadings = new Map();

// TODO(juliacordero): Uncomment once attachmentCount functionality
// is re-enabled
/* Headings.set(
  'Attachments', extractAttachmentsHeadings
); */
gridHeadings.set(
  'Blocked', extractBlockedHeadings
);
gridHeadings.set(
  'BlockedOn', extractBlockedOnHeadings
);
gridHeadings.set(
  'Blocking', extractBlockingHeadings
);
gridHeadings.set(
  'Component', extractComponentHeadings
);
gridHeadings.set(
  'Reporter', extractReporterHeadings
);
gridHeadings.set(
  'Stars', extractStarsHeadings
);
gridHeadings.set(
  'Status', extractStatusHeadings
);
gridHeadings.set(
  'Type', extractTypeHeadings
);

// Extract headings functions
// TODO(juliacordero): Uncomment once attachmentCount functionality
// is re-enabled
/* function extractAttachmentsHeadings(issue, keys) { //num sort
  keys.push(issue.attachmentCount);
  return keys;
} */

function extractBlockedHeadings(issue, keys) {
  if (issue.blockedOnIssueRefs) {
    keys.push('Yes');
  } else if (!issue.blockedOnIssueRefs) {
    keys.push('No');
  }
  return keys;
}

function extractBlockedOnHeadings(issue, keys) {
  if (!issue.blockedOnIssueRefs) {
    keys.push('----');
  } else {
    for (const blocked of issue.blockedOnIssueRefs) {
      const displayName = blocked.projectName + ':' + blocked.localId;
      keys.push(displayName);
    }
  }
  return keys;
}

function extractBlockingHeadings(issue, keys) {
  if (!issue.blockingIssueRefs) {
    keys.push('----');
  } else {
    for (const blocking of issue.blockingIssueRefs) {
      const displayName = blocking.projectName + ':' + blocking.localId;
      keys.push(displayName);
    }
  }
  return keys;
}

function extractComponentHeadings(issue, keys) {
  if (!issue.componentRefs) {
    keys.push('----');
  } else {
    for (const component of issue.componentRefs) {
      keys.push(component.path);
    }
  }
  return keys;
}

function extractReporterHeadings(issue, keys) {
  keys.push(issue.reporterRef.displayName);
  return keys;
}

function extractStarsHeadings(issue, keys) {
  keys.push(issue.starCount);
  return keys;
}

function extractStatusHeadings(issue, keys) {
  keys.push(issue.statusRef.status);
  return keys;
}

function extractTypeHeadings(issue, keys) {
  const labelRefs = issue.labelRefs;
  if (!labelRefs) {
    return ['---'];
  } else {
    let typeFound = false;
    for (let i = 0; i < labelRefs.length; i++) {
      if (labelRefs[i].label.includes('Type')) {
        keys.push(labelRefs[i].label.substring(5));
        typeFound = true;
      }
      if (i == labelRefs.length-1 && !typeFound) {
        keys.push('----');
      }
    }
  }
  return keys;
}

const sortHeadings = new Map();

sortHeadings.set(
  'BlockedOn', alphanumSort
);
sortHeadings.set(
  'Blocking', alphanumSort
);
sortHeadings.set(
  'Stars', numSort
);

// Sort headings functions
function numSort(headings) {
  headings.sort(function(headerA, headerB) {
    return parseInt(headerA) - parseInt(headerB);
  });
  return headings;
}

function alphanumSort(headings) {
  headings.sort(function(headerA, headerB) {
    const resA = headerA.split(':');
    const resB = headerB.split(':');
    if (resA[0] != resB[0]) {
      return (headerA < headerB) ? -1 : (headerA > headerB) ? 1 : 0;
    } else {
      if (parseInt(resA[1]) < parseInt(resB[1])) {
        return -1;
      } else if (parseInt(resA[1]) > parseInt(resB[1])) {
        return 1;
      } else {
        return 0;
      }
    }
  });
  return headings;
}

// Outer function that runs each custom extracter function
function extractAnyHeadings(issues, attribute) {
  const axisHeadingsMap = new Map();
  const extracter = gridHeadings.get(attribute);
  for (const issue of issues) {
    let keys = [];
    keys = extracter(issue, keys);
    for (const key of keys) {
      if (!axisHeadingsMap.has(key)) {
        axisHeadingsMap.set(key, '');
      }
    }
  }
  let axisHeadingsList = Array.from(axisHeadingsMap.keys());
  if (sortHeadings.has(attribute)) {
    const sorter = sortHeadings.get(attribute);
    axisHeadingsList = sorter(axisHeadingsList);
  } else {
    axisHeadingsList.sort();
  }
  return axisHeadingsList;
}
export const extractIssueHeadings = {extractAnyHeadings};
