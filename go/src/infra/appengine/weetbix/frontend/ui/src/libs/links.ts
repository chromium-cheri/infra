// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { ClusterId } from '../services/rules';

export function linkToCluster(project: string, c: ClusterId): string {
    if (c.algorithm.startsWith('rules-')) {
        return linkToRule(project, c.id);
    } else {
        return `/p/${encodeURIComponent(project)}/clusters/${encodeURIComponent(c.algorithm)}/${encodeURIComponent(c.id)}`;
    }
}

export function linkToRule(project: string, ruleId: string): string {
    return `/p/${encodeURIComponent(project)}/rules/${encodeURIComponent(ruleId)}`;
}