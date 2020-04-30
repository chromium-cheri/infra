// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * @fileoverview This file collects helpers for extracting specific pieces of
 * data from v3 API.
 */

import {InvalidResourceNameError} from 'shared/errors.js';
import './typedef.js';

// Frontend equivalent of backend Regexes for resource names.
// https://source.chromium.org/chromium/infra/infra/+/master:appengine/monorail/api/resource_name_converters.py;l=26
const PROJECT_MEMBER_NAME_RE = /projects\/(\w+)\/members\/(\d+)/i;

/**
 * Converts a Project displayName in Project resource name.
 * @param {string} displayName
 * @return {ProjectName}
 */
export const displayNameToProjectName =
    (displayName) => `projects/${displayName.toLowerCase()}`;

/**
 * Extracts a Project name from a ProjectMember name.
 * @param {ProjectMemberName} projectMember
 * @return {string} The resource name of the Project the User is a member of.
 * @throws {InvalidResourceNameError} if the ProjectMember name is invalid.
 */
export const projectMemberNameToProjectName = (projectMember) => {
  const matches = projectMember.match(PROJECT_MEMBER_NAME_RE);
  if (!matches) {
    throw new InvalidResourceNameError('Invalid ProjectMember name.');
  }
  const [project] = matches;
  return displayNameToProjectName(project);
};
