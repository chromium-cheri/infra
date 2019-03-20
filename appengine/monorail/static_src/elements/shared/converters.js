// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Match: projectName:localIdFormat
const ISSUE_ID_REGEX = /(?:([a-z0-9-]+):)?(\d+)/i;

const TEXT_TO_STATUS_ENUM = {
  'NotSet': 'NOT_SET',
  'NeedsReview': 'NEEDS_REVIEW',
  'NA': 'NA',
  'ReviewRequested': 'REVIEW_REQUESTED',
  'ReviewStarted': 'REVIEW_STARTED',
  'NeedInfo': 'NEED_INFO',
  'Approved': 'APPROVED',
  'NotApproved': 'NOT_APPROVED',
};

const STATUS_ENUM_TO_TEXT = {
  '': 'NotSet',
  'NEEDS_REVIEW': 'NeedsReview',
  'NA': 'NA',
  'REVIEW_REQUESTED': 'ReviewRequested',
  'REVIEW_STARTED': 'ReviewStarted',
  'NEED_INFO': 'NeedInfo',
  'APPROVED': 'Approved',
  'NOT_APPROVED': 'NotApproved',
};

export function displayNameToUserRef(name) {
  return {displayName: name};
}

export function componentStringToRef(path) {
  return {path};
}

export function labelStringToRef(label) {
  return {label};
}

export function issueStringToRef(defaultProjectName, idStr) {
  const matches = idStr.match(ISSUE_ID_REGEX);
  if (!matches) {
    // TODO(zhangtiff): Add proper clientside form validation.
    throw new Error('Bug has an invalid input format');
  }
  const projectName = matches[1] ? matches[1] : defaultProjectName;
  const localId = Number.parseInt(matches[2]);
  return {localId, projectName};
}

export function statusStringToEnum(status) {
  return TEXT_TO_STATUS_ENUM[status];
}

export function statusEnumToString(statusEnum) {
  return STATUS_ENUM_TO_TEXT[statusEnum || ''];
}
