// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { useQuery } from 'react-query';
import { getAnalysisService } from '../services/analysis';

const useFetchFirstFailures = (project: string, clusterAlgorithm: string, clusterId: string) => {
  const analysisService = getAnalysisService();

  return useQuery(['firstFailures', project, clusterAlgorithm, clusterId], async () => await analysisService.firstFailures(
      {project, clusterAlgorithm, clusterId},
  ));
};

export default useFetchFirstFailures;
