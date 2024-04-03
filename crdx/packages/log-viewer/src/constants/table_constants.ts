// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

export const EMPTY_VALUE = '-';

export enum SummaryStyle {
  DEFAULT = 'default',

  // The style of a summary line that has been tagged as highlighted by the
  // comparative analysis.
  HIGHLIGHTED = 'highlighted',

  // The style of a summary line that the comparative analysis failed to find
  // any references for.
  GREYED = 'greyed',
}

/**
 * Logs table sort order.
 */
export enum SortOrder {
  ASC = 'asc',
  DESC = 'desc',
}
export interface LogsTableEntry {
  entryId: string;
  logFile: string;
  fileNumber?: number;
  timestamp?: string;
  severity?: string;
  summary: string;
  fullName: string;
  line?: number;
  summaryStyle: SummaryStyle;
  normalizedSummary?: string;
  // Whether to enable the context action menu.
  enableContextActionMenu: boolean;
  // Comparison mode controls
  chunkId?: number;
  enableExpansion?: boolean;
}
