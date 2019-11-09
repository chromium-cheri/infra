// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {EMPTY_FIELD_VALUE,
  stringValuesForIssueField} from 'shared/issue-fields.js';
import {getTypeForFieldName, fieldTypes} from 'shared/issue-fields';


const DEFAULT_HEADER_VALUE = 'All';

// A list of the valid default field names available in an issue grid.
// High cardinality fields must be excluded, so the grid only includes a subset
// of AVAILABLE FIELDS.
export const DEFAULT_GRID_FIELD_NAMES = [
  'Project',
  'Attachments',
  'Blocked',
  'BlockedOn',
  'Blocking',
  'Component',
  'MergedInto',
  'Reporter',
  'Stars',
  'Status',
  'Type',
  'Owner',
];

const GROUPABLE_FIELD_TYPES = new Set([
  fieldTypes.DATE_TYPE,
  fieldTypes.ENUM_TYPE,
  fieldTypes.USER_TYPE,
  fieldTypes.INT_TYPE,
]);

/**
 * Returns the fields available given these fieldDefs and labelFields.
 *
 * A special value of 'None' will always be preprended to the otherwise sorted
 * list returned.
 *
 * @param {Iterable<FieldDef>} fieldDefs
 * @param {Iterable<string>} labelFields
 * @return {Array<string>}
 */
export function getAvailableGridFields(fieldDefs = [], labelFields = []) {
  // TODO(jessan): Consider whether the deduplication is needed.
  const gridFieldSet = new Set([...DEFAULT_GRID_FIELD_NAMES, ...labelFields]);
  for (const fd of fieldDefs) {
    if (GROUPABLE_FIELD_TYPES.has(fd.fieldRef.type)) {
      gridFieldSet.add(fd.fieldRef.fieldName);
    }
  };

  const gridFieldList = [...gridFieldSet];
  gridFieldList.sort();
  gridFieldList.unshift('None');
  return gridFieldList;
};

// Sort headings functions
// TODO(zhangtiff): Find some way to restructure this code to allow
// sorting functions to sort with raw types instead of stringified values.

/**
 * @param {string} strA
 * @param {string} strB
 * @return {number} See Array.sort.
 */
function intStrComparator(strA, strB) {
  return parseInt(strA) - parseInt(strB);
}

/**
 * @param {string} issueRefStrA
 * @param {string} issueRefStrB
 * @return {number} See Array.sort.
 */
function issueRefComparator(issueRefStrA, issueRefStrB) {
  const issueRefA = issueRefStrA.split(':');
  const issueRefB = issueRefStrB.split(':');
  if (issueRefA[0] != issueRefB[0]) {
    return issueRefStrA.localeCompare(issueRefStrB);
  } else {
    return parseInt(issueRefA[1]) - parseInt(issueRefB[1]);
  }
}

// TODO(juliacordero): handle sorting ad hoc values
/**
 * @param {Set<string>} headingSet The headers found for the field.
 * @param {string} field The field on which we're sorting.
 * @return {Array}
 */
function sortHeadings(headingSet, field) {
  let sorter;
  if (headingSet.has(field)) { // TODO(jessan): What is this checking?
    const type = getTypeForFieldName(field);
    if (type === fieldTypes.ISSUE_TYPE) {
      sorter = issueRefComparator;
    } else if (type === fieldTypes.INT_TYPE) {
      sorter = intStrComparator;
    }
  }

  // Track whether EMPTY_FIELD_VALUE is present, and ensure that
  // it is sorted to the last position even for custom fields.
  // TODO(jessan): although convenient, it is bad practice to mutate parameters.
  const hasEmptyFieldValue = headingSet.delete(EMPTY_FIELD_VALUE);
  const headingsList = [...headingSet];

  headingsList.sort(sorter);

  if (hasEmptyFieldValue) {
    headingsList.push(EMPTY_FIELD_VALUE);
  }
  return headingsList;
}

/**
 * @param {string} x Header value.
 * @param {string} y Header value.
 * @return {string} The key for the groupedIssue map.
 * TODO(jessan): Make a GridData class, which avoids exposing this logic.
 */
export function makeGridCellKey(x, y) {
  // Note: Some possible x and y values contain ':', '-', and other
  // non-word characters making delimiter options limited.
  return x + ' + ' + y;
}

/**
 * @param {Issue} issue
 * @param {string} field
 * @param {string} projectName
 * @param {Map} fieldDefMap
 * @param {Set} labelPrefixSet
 * @return {Array<string>}
 */
function getValuesForIssueField(issue, field, projectName, fieldDefMap,
    labelPrefixSet) {
  // If the field was not provided, the default header is the value.
  if (!field) {
    return [DEFAULT_HEADER_VALUE];
  }
  const values = stringValuesForIssueField(issue, field,
      projectName, fieldDefMap, labelPrefixSet);
  // If the field is provided, but the issue has no values associated with it,
  // return the empty value.
  if (values.length == 0) {
    return [EMPTY_FIELD_VALUE];
  }
  // Otherwise, return the values for the field for the issue given.
  return values;
}

/**
 * Groups issues by their values for the given fields.
 *
 * @param {Array<Issue>} issues The issues we are grouping.
 * @param {string} xField name of the field for grouping columns.
 * @param {string} yField name of the field for grouping rows.
 * @param {string} projectName
 * @param {Map} fieldDefMap
 * @param {Set} labelPrefixSet
 * @return {Object} Grid data
 *   - groupedIssues: A map of issues grouped by thir xField and yField values.
 *   - xHeadings: sorted headings for columns.
 *   - yHeadings: sorted headings for rows.
 */
export function extractGridData(issues, xField = '', yField = '',
    projectName = '', fieldDefMap = new Map(), labelPrefixSet = new Set()) {
  const xHeadingsSet = new Set();
  const yHeadingsSet = new Set();
  const groupedIssues = new Map();
  for (const issue of issues) {
    const xValues = getValuesForIssueField(issue, xField,
        projectName, fieldDefMap, labelPrefixSet);
    const yValues = getValuesForIssueField(issue, yField,
        projectName, fieldDefMap, labelPrefixSet);
    // Find every combo of 'xValue yValue' that the issue belongs to
    // and add it into that cell.
    // Also record each x and y value to be used as a header for the grid.
    for (const xValue of xValues) {
      xHeadingsSet.add(xValue);
      for (const yValue of yValues) {
        yHeadingsSet.add(yValue);
        const cellKey = makeGridCellKey(xValue, yValue);
        if (groupedIssues.has(cellKey)) {
          groupedIssues.get(cellKey).push(issue);
        } else {
          groupedIssues.set(cellKey, [issue]);
        }
      }
    }
  }

  return {
    groupedIssues,
    xHeadings: sortHeadings(xHeadingsSet, xField),
    yHeadings: sortHeadings(yHeadingsSet, yField),
  };
}
