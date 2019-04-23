// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import axe from 'axe-core';

// With lists a and b, get the elements that are in a but not in b.
// result = a - b
export function arrayDifference(listA, listB, equals) {
  if (!equals) {
    equals = (a, b) => (a === b);
  }
  listA = listA || [];
  listB = listB || [];
  return listA.filter((a) => {
    return !listB.find((b) => (equals(a, b)));
  });
}

// Check if a string has a prefix, ignoring case.
export function hasPrefix(str, prefix) {
  return str.toLowerCase().startsWith(prefix.toLowerCase());
}

export function removePrefix(str, prefix) {
  return str.substr(prefix.length);
}

// TODO(zhangtiff): Make this more grammatically correct for
// more than two items.
export function arrayToEnglish(arr) {
  if (!arr) return '';
  return arr.join(' and ');
}

export function isEmptyObject(obj) {
  return Object.keys(obj).length === 0;
}

export function equalsIgnoreCase(a, b) {
  return a.toLowerCase() === b.toLowerCase();
}

export async function auditA11y(element) {
  // Performance tip: try restricting the analysis using
  // https://github.com/dequelabs/axe-core/blob/develop/doc/API.md#use-resulttypes
  const options = {};

  // Adjust this set to make tests more/less permissible.
  const reportImpact = new Set(['critical', 'serious', 'moderate', 'minor']);
  const results = await axe.run(element, options);

  const msgs = [];
  results.violations.forEach((result) => {
    if (reportImpact.has(result.impact)) {
      msgs.push(`[${result.impact}] ${result.description}`);
    }
  });
  assert(msgs.length == 0, '\n' + msgs.join('\n'));
}
