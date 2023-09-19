// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { Auth } from './auth';

export enum DirectoryNodeType {
  DIRECTORY = 'DIRECTORY',
  FILENAME = 'FILENAME',
}

export enum MetricType {
  LINE = 'LINE',
}

export interface CoverageMetric {
  name: string,
  covered: number,
  total: number,
}

export interface SummaryNode {
  name: string,
  path: string,
  summaries: CoverageMetric[]
}

export interface Summary {
  dirs: SummaryNode[],
  files: SummaryNode[],
  path: string,
  summaries: CoverageMetric[]
}

export interface Platform {
  platform: string,
  bucket: string,
  builder: string,
  coverageTool: string,
  uiName: string,
  availableRevision: string,
  avaialbleModifierId: string,
}


export interface GetProjectDefaultConfigRequest {
  luci_project: string,
  revision: string,
  modifier_id: string,
}

export interface GetProjectDefaultConfigResponse {
  host: string,
  defaultPlatform: string,
  project: string,
  ref: string,
  platforms: Platform[]
  revision: string,
  modifierId: string,
}

export interface GetSummaryCoverageRequest {
  gitiles_host: string,
  gitiles_project: string,
  gitiles_ref: string,
  gitiles_revision: string,
  path: string,
  unit_tests_only: boolean,
  data_type: string,
  bucket: string,
  builder: string
}

export interface GetSummaryCoverageResponse {
  summary: Summary
}

export const prpcClient = {
  call: async function <Type>(
      auth: Auth,
      service: string,
      method: string,
      message: unknown,
  ): Promise<Type> {
    return auth.validateOrRedirect().then(async (auth) => {
      if (auth === undefined) {
        return;
      }
      const url = `/prpc/${service}/${method}`;
      const response = await fetch(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Accept': 'application/json',
          'Authorization': 'OAuth ' + auth?.accessToken,
        },
        body: JSON.stringify(message),
      });
      const text = await response.text();
      if (text.startsWith(')]}\'')) {
        return JSON.parse(text.substring(4));
      } else {
        throw text;
      }
    });
  },
};

export async function getSummaryCoverage(
    auth: Auth,
    request: GetSummaryCoverageRequest,
):
  Promise<GetSummaryCoverageResponse> {
  const resp: GetSummaryCoverageResponse = await prpcClient.call(
      auth,
      'test_resources.Coverage',
      'GetCoverageSummary',
      request,
  );
  return resp;
}
