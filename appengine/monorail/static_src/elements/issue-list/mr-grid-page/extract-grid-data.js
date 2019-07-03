// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

const gridHeadings = new Map();
const NO_HEADER_VALUE = '----';

// TODO(juliacordero): Uncomment once attachmentCount functionality
// is re-enabled
/* Headings.set(
  'Attachments',
  {
    extractor: extractAttachmentsHeadings,
    sorter: countSort,
  }
); */
gridHeadings.set(
  'Blocked',
  {
    extractor: extractBlockedHeadings,
    sorter: null,
  }
);
gridHeadings.set(
  'BlockedOn',
  {
    extractor: extractBlockedOnHeadings,
    sorter: issueRefStringSort,
  }
);
gridHeadings.set(
  'Blocking',
  {
    extractor: extractBlockingHeadings,
    sorter: issueRefStringSort,
  }
);
gridHeadings.set(
  'Component',
  {
    extractor: extractComponentHeadings,
    sorter: null,
  }
);
gridHeadings.set(
  'Reporter',
  {
    extractor: extractReporterHeadings,
    sorter: null,
  }
);
gridHeadings.set(
  'Stars',
  {
    extractor: extractStarsHeadings,
    sorter: countSort,
  }
);
gridHeadings.set(
  'Status',
  {
    extractor: extractStatusHeadings,
    sorter: null,
  }
);
gridHeadings.set(
  'Type',
  {
    extractor: extractTypeHeadings,
    sorter: null,
  }
);

// Extract headings functions
// TODO(juliacordero): Uncomment once attachmentCount functionality
// is re-enabled (bug# 5857)
/* function extractAttachmentsHeadings(issue, keysSet) { // countSort
  keysSet.add(issue.attachmentCount);
  return keysSet;
} */

function extractBlockedHeadings(issue, keysSet) {
  if (issue.blockedOnIssueRefs) {
    keysSet.add('Yes');
  } else if (!issue.blockedOnIssueRefs) {
    keysSet.add('No');
  }
  return keysSet;
}

function extractBlockedOnHeadings(issue, keysSet) {
  if (!issue.blockedOnIssueRefs) {
    keysSet.add(NO_HEADER_VALUE);
  } else {
    for (const blocked of issue.blockedOnIssueRefs) {
      const displayName = blocked.projectName + ':' + blocked.localId;
      keysSet.add(displayName);
    }
  }
  return keysSet;
}

function extractBlockingHeadings(issue, keysSet) {
  if (!issue.blockingIssueRefs) {
    keysSet.add(NO_HEADER_VALUE);
  } else {
    for (const blocking of issue.blockingIssueRefs) {
      const displayName = blocking.projectName + ':' + blocking.localId;
      keysSet.add(displayName);
    }
  }
  return keysSet;
}

function extractComponentHeadings(issue, keysSet) {
  if (!issue.componentRefs) {
    keysSet.add(NO_HEADER_VALUE);
  } else {
    for (const component of issue.componentRefs) {
      keysSet.add(component.path);
    }
  }
  return keysSet;
}

function extractReporterHeadings(issue, keysSet) {
  keysSet.add(issue.reporterRef.displayName);
  return keysSet;
}

function extractStarsHeadings(issue, keysSet) {
  keysSet.add(issue.starCount);
  return keysSet;
}

function extractStatusHeadings(issue, keysSet) {
  keysSet.add(issue.statusRef.status);
  return keysSet;
}

function extractTypeHeadings(issue, keysSet) {
  const labelRefs = issue.labelRefs;
  if (!labelRefs) {
    return ['---'];
  } else {
    let typeFound = false;
    for (let i = 0; i < labelRefs.length; i++) {
      if (labelRefs[i].label.includes('Type')) {
        keysSet.add(labelRefs[i].label.substring(5));
        typeFound = true;
      }
      if (i == labelRefs.length-1 && !typeFound) {
        keysSet.add(NO_HEADER_VALUE);
      }
    }
  }
  return keysSet;
}

// Sort headings functions
function countSort(headings) {
  headings.sort(function(headerA, headerB) {
    return parseInt(headerA) - parseInt(headerB);
  });
  return headings;
}

function issueRefStringSort(headings) {
  headings.sort(function(headerA, headerB) {
    const issueRefA = headerA.split(':');
    const issueRefB = headerB.split(':');
    if (issueRefA[0] != issueRefB[0]) {
      return headerA.localeCompare(headerB);
    } else {
      return parseInt(issueRefA[1]) - parseInt(issueRefB[1]);
    }
  });
  return headings;
}

// Outer function that runs each custom extractor function
export function extractHeadings(issues, attribute) {
  const axisHeadingsSet = new Set();
  const extractor = gridHeadings.get(attribute).extractor;
  for (const issue of issues) {
    extractor(issue, axisHeadingsSet);
  }
  let axisHeadingsList = [...axisHeadingsSet];
  if (gridHeadings.get(attribute).sorter) {
    const sorter = gridHeadings.get(attribute).sorter;
    axisHeadingsList = sorter(axisHeadingsList);
  } else {
    axisHeadingsList.sort();
  }
  return axisHeadingsList;
}

// TODO(juliacordero): write functions to extract from custom fields
export function extractGridHeadings(issues, attribute) {
  let headers = [];
  if (attribute) {
    headers = extractHeadings(issues, attribute);
  } else {
    if (!headers.includes('All')) {
      headers.push('All');
    }
  }
  return headers;
}
