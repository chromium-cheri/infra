// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { AuthorizedPrpcClient } from '../clients/authorized_client';

export const getAnalysisService = () => {
  const client = new AuthorizedPrpcClient();
  return new AnalysisService(client);
};

// A service to handle projects related gRPC requests.
export class AnalysisService {
  private static SERVICE = 'weetbix.v1.Analysis';

  client: AuthorizedPrpcClient;

  constructor(client: AuthorizedPrpcClient) {
    this.client = client;
  }

  async firstFailures(request: FirstFailuresRequest): Promise<FirstFailuresResponse> {
    return this.client.call(AnalysisService.SERVICE, 'FirstFailures', request);
  }
}

// eslint-disable-next-line @typescript-eslint/no-empty-interface
export interface FirstFailuresRequest {
    project: string;
    clusterAlgorithm: string;
    clusterId: string;
}

export interface Invocation {
    invocationId: string;
    creationTime: string;
    totalResults: number;
    failingResults: number;
    failingResultsInCluster: number;
    commitPosition: number
}

export interface VariantDefinition {
  def: {[key: string]: string};
}

export interface FirstVariantFailures {
    testId: string;
    realm: string;
    variantHash: string;
    firstFailureTime: string;
    variant: VariantDefinition;
    invocations: Invocation[];
}

export interface FirstFailuresResponse {
    variants: FirstVariantFailures[] | null
}
