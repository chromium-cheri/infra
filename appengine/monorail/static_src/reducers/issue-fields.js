// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * @fileoverview Intersection of issue and project Redux data.
 *
 * Reference: https://github.com/erikras/ducks-modular-redux
 */
import {createSelector} from 'reselect';

import * as project from './project.js';
import {defaultIssueFieldMap, fieldTypes, approvalApproversToMap,
  APPROVER_COL_SUFFIX_REGEX,
  approvalValuesToMap,
  PHASE_FIELD_COL_DELIMITER_REGEX,
  fieldValuesToMap} from 'shared/issue-fields.js';
import {relativeTime} from
  'elements/chops/chops-timestamp/chops-timestamp-helpers.js';
import {labelRefsToStrings, issueRefsToStrings, componentRefsToStrings,
  userRefsToDisplayNames, statusRefsToStrings, labelNameToLabelPrefix,
} from 'shared/converters.js';
import { fieldValueMapKey } from 'shared/metadata-helpers.js';
import { removePrefix } from 'shared/helpers.js';

export const extractFieldFromIssue = createSelector(project.projectName, project.labelPrefixSet,
  project.fieldDefMap, (projectName, labelPrefixSet, fieldDefMap) => {
    return (issue, columnName) => {
      const columnKey = columnName.toLowerCase();

      // Look at whether the field is a built in field first.
      if (defaultIssueFieldMap.has(columnKey)) {
        const bakedFieldDef = defaultIssueFieldMap.get(columnKey);
        const values = bakedFieldDef.extractor(issue);
        switch (bakedFieldDef.type) {
          case fieldTypes.ISSUE_TYPE:
            return issueRefsToStrings(values, projectName);
          case fieldTypes.COMPONENT_TYPE:
            return componentRefsToStrings(values);
          case fieldTypes.LABEL_TYPE:
            return labelRefsToStrings(values);
          case fieldTypes.USER_TYPE:
            return userRefsToDisplayNames(values);
          case fieldTypes.STATUS_TYPE:
            return statusRefsToStrings(values);
          case fieldTypes.TIME_TYPE:
            // TODO(zhangtiff): Find a way to dynamically update displayed
            // time without page reloads.
            return values.map((time) => relativeTime(new Date(time * 1000)));
        }
        return values.map((value) => `${value}`);
      }

      // Handle custom approval field approver columns.
      const found = columnKey.match(APPROVER_COL_SUFFIX_REGEX);
      if (found) {
        const approvalName = columnKey.slice(0, -found[0].length);
        const approvalFieldKey = fieldValueMapKey(approvalName);
        if (fieldDefMap.has(approvalFieldKey)) {
          const approvalApproversMap = approvalApproversToMap(issue.approvalValues);
          if (approvalApproversMap.has(approvalFieldKey)) {
            return approvalApproversMap.get(approvalFieldKey);
          }
        }
      }

      // Handle custom approval field columns.
      if (fieldDefMap.has(columnKey) && fieldDefMap.get(columnKey).fieldRef &&
          fieldDefMap.get(columnKey).fieldRef.type == fieldTypes.APPROVAL_TYPE) {
        const approvalValuesMap = approvalValuesToMap(issue.approvalValues);
        if (approvalValuesMap.has(columnKey)) {
          return approvalValuesMap.get(columnKey);
        }
      }

      // Handle custom fields.
      let fieldValueKey = columnKey;
      let fieldNameKey = columnKey;
      if (columnKey.match(PHASE_FIELD_COL_DELIMITER_REGEX)) {
        let phaseName;
        [phaseName, fieldNameKey] = columnKey.split(
            PHASE_FIELD_COL_DELIMITER_REGEX);
        // key for fieldValues Map contain the phaseName, if any.
        fieldValueKey = fieldValueMapKey(fieldNameKey, phaseName);
      }
      if (fieldDefMap.has(fieldNameKey)) {
        const fieldValuesMap = fieldValuesToMap(issue.fieldValues);
        if (fieldValuesMap.has(fieldValueKey)) {
          return fieldValuesMap.get(fieldValueKey);
        }
      }

      // Label options are last in precedence.
      if (labelPrefixSet.has(columnKey)) {
        const matchingLabels = (issue.labelRefs || []).filter((labelRef) => {
          const labelPrefixKey = labelNameToLabelPrefix(
              labelRef.label).toLowerCase();
          return columnKey === labelPrefixKey;
        });
        const labelPrefix = columnKey + '-';
        return matchingLabels.map(
            (labelRef) => removePrefix(labelRef.label, labelPrefix));
      }

      return [];
    };
});