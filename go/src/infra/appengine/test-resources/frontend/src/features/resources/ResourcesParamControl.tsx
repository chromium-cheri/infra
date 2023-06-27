// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { useContext, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import MetricsContext from '../context/MetricsContext';

export const PAGE = 'page';
export const ROWS_PER_PAGE = 'rows';
export const FILTER = 'filter';
export const DATE = 'date';
export const PERIOD = 'period';
export const SORT_BY = 'sort';
export const ASCENDING = 'asc';

function ResourcesParamControls() {
  const { states } = useContext(MetricsContext);

  const [search, setSearchParams] = useSearchParams();
  useEffect(() => {
    search.set(PAGE, String(states.page));
    search.set(ROWS_PER_PAGE, String(states.rowsPerPage));
    search.set(FILTER, states.filter);
    search.set(DATE, states.date);
    search.set(PERIOD, states.period);
    search.set(SORT_BY, states.sort);
    search.set(ASCENDING, states.ascending);
    setSearchParams(search);
  }, [states]);

  return (<></>);
}

export default ResourcesParamControls;
