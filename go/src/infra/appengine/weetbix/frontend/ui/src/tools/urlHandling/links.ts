// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { ClusterId } from '../../services/rules';
import { Changelist } from '../failures_tools';

export const linkToCluster = (project: string, c: ClusterId): string => {
  if (c.algorithm.startsWith('rules-')) {
    return linkToRule(project, c.id);
  } else {
    const projectEncoded = encodeURIComponent(project);
    const algorithmEncoded = encodeURIComponent(c.algorithm);
    const idEncoded = encodeURIComponent(c.id);
    return `/p/${projectEncoded}/clusters/${algorithmEncoded}/${idEncoded}`;
  }
};

export const linkToRule = (project: string, ruleId: string): string => {
  const projectEncoded = encodeURIComponent(project);
  const ruleIdEncoded = encodeURIComponent(ruleId);
  return `/p/${projectEncoded}/rules/${ruleIdEncoded}`;
};

export const failureLink = (testId: string | null, invocationId: string | null) => {
  const query = `ID:${testId} `;
  if (invocationId?.startsWith('build-')) {
    return `https://ci.chromium.org/ui/b/${invocationId.replace('build-', '')}/test-results?q=${encodeURIComponent(query)}`;
  }
  return `https://ci.chromium.org/ui/inv/${invocationId}/test-results?q=${encodeURIComponent(query)}`;
};

export const historyLink = (realm: string, testId: string, variantHash: string) => {
  return `https://ci.chromium.org/ui/test/${encodeURIComponent(realm)}/${encodeURIComponent(testId)}?q=VHASH%3A${encodeURIComponent(variantHash)}`;
}

export const clLink = (cl: Changelist) => {
  return `https://${cl.host}/c/${cl.change}/${cl.patchset}`;
};
export const clName = (cl: Changelist) => {
  const host = cl.host.replace('-review.googlesource.com', '');
  return `${host}/${cl.change}/${cl.patchset}`;
};
