// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
const PROJECT_NAME_PATTERN = '[a-z0-9][-a-z0-9]*[a-z0-9]';

const PROJECT_MEMBER_NAME_REGEX = new RegExp(
    `projects/(${PROJECT_NAME_PATTERN})/members/(\d+)`);

/**
 * Custom error class for handling invalidly formatted resource names.
 */
export class ResourceNameError extends Error {
  /** @override */
  constructor(message) {
    super(message || 'Invalid resource name format');
  }
}

/**
 * Returns a FieldMask given an array of string paths.
 * https://developers.google.com/protocol-buffers/docs/reference/csharp/class/google/protobuf/well-known-types/field-mask#paths
 * https://source.chromium.org/chromium/chromium/src/+/master:third_party/protobuf/python/google/protobuf/internal/well_known_types.py;l=425;drc=e10d98917fee771b0947a57468d1cadac446bc42
 * @param {Array<string>} paths The given paths to turn into a field mask.
 *   These should be a comma separated list of camel case strings.
 * @return {string}
 */
export function pathsToFieldMask(paths) {
  return paths.join(',');
}

/**
 * Gets the displayName of the Project referenced in a ProjectMember
 * resource name.
 * @param {ProjectMemberName} projectMember ProjectMember resource name.
 * @return {string} A display name for a project.
 */
export function extractProjectFromProjectMember(projectMember) {
  const matches = projectMember.match(PROJECT_MEMBER_NAME_REGEX);
  if (!matches) {
    throw new ResourceNameError();
  }
  return matches[1];
}

/**
 * Converts a given ProjectMemberName to just the ProjectName segment present.
 * @param {ProjectMemberName} projectMember Resource name of a ProjectMember.
 * @return {ProjectName} Resource name of the referenced project.
 */
export function projectMemberToProjectName(projectMember) {
  const project = extractProjectFromProjectMember(projectMember);
  return `projects/${project}`;
}
