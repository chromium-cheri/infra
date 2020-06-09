// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import 'shared/typedef.js';

// Note: Although the API accepts user resource names with an email
// address embedded, the API will never return resource names in this format.
// As a result, the frontend should generally not need to parse user
// resource names containing emails.
const USER_NAME_REGEX = /^users\/(\d+)/i;
const PROJECT_STAR_NAME_REGEX = /^users\/(\d+)\/projectStars\/(\d+)/i;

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
 * Extracts the resource name for a user from
 * @param {ProjectStarName} projectStar The resource name of the ProjectStar.
 * @return {UserName} The resource name of the User who starred the project.
 */
export function userFromProjectStarName(projectStar) {
  if (!projectStar || !projectStar.match(PROJECT_STAR_NAME_REGEX)) return;
  const match = projectStar.match(USER_NAME_REGEX);
  if (!match) return;
  return match[0];
}
