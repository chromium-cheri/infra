// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { createContext, useState } from 'react';
import { FetchTestMetricsResponse } from '../api/resources';

type MetricContextProviderProps = {
  children: React.ReactNode
}

interface MetricContextValue {
  testMetricsResponse: FetchTestMetricsResponse | null;
  setMetrics: React.Dispatch<React.SetStateAction<FetchTestMetricsResponse | null>>;
}

const MetricContext = createContext<MetricContextValue
| null>(null);

export const MetricContextProvider = ({ children } : MetricContextProviderProps) => {
  const [testMetricsResponse, setMetrics] = useState<FetchTestMetricsResponse | null>(null);
  return (
    <MetricContext.Provider value={{ testMetricsResponse, setMetrics }}>
      { children }
    </MetricContext.Provider>
  );
};

export default MetricContext;
